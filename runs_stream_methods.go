package sigvard

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// The run's metrics and console: reads of what is stored, and streams that read the
// history, follow the live topic, drop what they already gave, read the gap after a reconnect and end with the run.

// runLineTime is how a console line's or a metric point's time is written: an ISO time in UTC with milliseconds.
const runLineTime = "2006-01-02T15:04:05.000Z07:00"

// MetricSeries answers every series of the run's metrics from sinceStep (0: the first), as stored.
func (s *RunsService) MetricSeries(ctx context.Context, runID string, sinceStep int, opts ...RequestOption) ([]MetricSeriesView, error) {
	return s.client.Raw.GetRunMetrics(ctx, GetRunMetricsParams{ID: runID, SinceStep: Ptr(sinceStep)}, opts...)
}

// Metrics answers the run's metrics as one stream of points: what was logged from options.SinceStep, then
// each new step as the run logs it (run:{id}:metrics), with what a reconnect missed read again and nothing given twice;
// it ends when the run ends. options.HistoryOnly reads the history only; options may be nil. Within a series, points
// come in step order. Closing the stream stops reading, never the run.
//
//	metrics := client.Runs.Metrics(ctx, runID, &sigvard.RunMetricsOptions{Names: []string{"train/loss"}})
//	defer metrics.Close()
//	for point, err := range metrics.All() { ... }
func (s *RunsService) Metrics(ctx context.Context, runID string, options *RunMetricsOptions) *Stream[RunMetricPoint] {
	var o RunMetricsOptions
	if options != nil {
		o = *options
	}
	from := o.SinceStep
	last := map[string]int{}
	lastStep := from
	read := func(ctx context.Context, since int) ([]RunMetricPoint, error) {
		series, err := s.MetricSeries(ctx, runID, since)
		if err != nil {
			return nil, err
		}
		return runPointsOfSeries(series), nil
	}
	spec := runFeedSpec[RunMetricPoint]{
		history: func(ctx context.Context) ([]RunMetricPoint, error) { return read(ctx, from) },
		gap:     func(ctx context.Context) ([]RunMetricPoint, error) { return read(ctx, lastStep) },
		ended:   func(ctx context.Context) (bool, error) { return s.ended(ctx, runID) },
		fresh: func(point RunMetricPoint) bool {
			if len(o.Names) > 0 && !slices.Contains(o.Names, point.Name) {
				return false
			}
			if previous, seen := last[point.Name]; point.Step < from || (seen && point.Step <= previous) {
				return false
			}
			last[point.Name] = point.Step
			lastStep = max(lastStep, point.Step)
			return true
		},
		subscribe: func(ctx context.Context, listener *runFeedListener[RunMetricPoint]) (func() error, error) {
			return runFollowRun(ctx, s.client.Events, runID, listener, func() (func() error, error) {
				return On(ctx, s.client.Events, TopicRunMetrics, []string{runID}, func(frame MetricsFrame, _ string) {
					listener.items(runPointsOfFrame(frame))
				}, &OnOptions{OnReconnect: listener.gap, OnError: listener.fail, OnEnd: listener.closed})
			})
		},
	}
	return runFeedStream(ctx, spec, !o.HistoryOnly, o.PollInterval)
}

// EventLines answers the run's console lines, newest first: the latest params.Limit, or those up to params.Until or
// from params.Since (params may be nil; its ID is set from runID).
func (s *RunsService) EventLines(ctx context.Context, runID string, params *GetRunEventsParams, opts ...RequestOption) ([]RunEventView, error) {
	var p GetRunEventsParams
	if params != nil {
		p = *params
	}
	p.ID = runID
	return s.client.Raw.GetRunEvents(ctx, p, opts...)
}

// EventPages answers the whole console as a pager read backwards, newest first, limit lines a page (0: 100), the line
// on a page's boundary given once:
//
//	for line, err := range client.Runs.EventPages(runID, 0).All(ctx) { ... }
func (s *RunsService) EventPages(runID string, limit int, opts ...RequestOption) *Pager[RunEventView, string] {
	if limit <= 0 {
		limit = 100
	}
	var boundary map[string]bool
	return ByCursor(func(ctx context.Context, until string) ([]RunEventView, string, error) {
		params := GetRunEventsParams{Limit: Ptr(limit)}
		if until == "" {
			boundary = nil
		} else {
			params.Until = Ptr(until)
		}
		lines, err := s.EventLines(ctx, runID, &params, opts...)
		if err != nil {
			return nil, "", err
		}
		items := make([]RunEventView, 0, len(lines))
		for _, line := range lines {
			if !boundary[runLineKey(line.Timestamp, line.Level, line.Message)] {
				items = append(items, line)
			}
		}
		oldest := ""
		if len(lines) > 0 {
			oldest = lines[len(lines)-1].Timestamp
		}
		boundary = map[string]bool{}
		for _, line := range lines {
			if line.Timestamp == oldest {
				boundary[runLineKey(line.Timestamp, line.Level, line.Message)] = true
			}
		}
		if len(lines) >= limit && len(items) > 0 {
			return items, oldest, nil
		}
		return items, "", nil
	})
}

// Events answers the run's console as one stream: the latest options.Tail lines (100 by default), oldest
// first, then each line as the run writes it (run:{id}:events), with what a reconnect missed read again and nothing
// given twice; it ends when the run ends. options.HistoryOnly reads the latest lines only; EventPages reads further
// back; options may be nil. Closing the stream stops reading, never the run.
func (s *RunsService) Events(ctx context.Context, runID string, options *RunEventsOptions) *Stream[RunConsoleLine] {
	var o RunEventsOptions
	if options != nil {
		o = *options
	}
	tail := o.Tail
	if tail <= 0 {
		tail = 100
	}
	var (
		lastAt        time.Time
		lastTimestamp string
		seen          = map[string]bool{}
	)
	read := func(ctx context.Context, params GetRunEventsParams) ([]RunConsoleLine, error) {
		views, err := s.EventLines(ctx, runID, &params)
		if err != nil {
			return nil, err
		}
		lines := make([]RunConsoleLine, len(views))
		for i, view := range views {
			level := view.Level
			if level == "" {
				level = "info"
			}
			lines[len(views)-1-i] = RunConsoleLine{Timestamp: view.Timestamp, Level: level, Message: view.Message}
		}
		return lines, nil
	}
	spec := runFeedSpec[RunConsoleLine]{
		history: func(ctx context.Context) ([]RunConsoleLine, error) {
			return read(ctx, GetRunEventsParams{Limit: Ptr(tail)})
		},
		gap: func(ctx context.Context) ([]RunConsoleLine, error) {
			if lastTimestamp == "" {
				return read(ctx, GetRunEventsParams{Limit: Ptr(tail)})
			}
			return read(ctx, GetRunEventsParams{Since: Ptr(lastTimestamp), Limit: Ptr(1000)})
		},
		ended: func(ctx context.Context) (bool, error) { return s.ended(ctx, runID) },
		fresh: func(line RunConsoleLine) bool {
			at, err := time.Parse(time.RFC3339Nano, line.Timestamp)
			if err != nil {
				return true
			}
			key := runLineKey("", line.Level, line.Message)
			if at.Before(lastAt) || (at.Equal(lastAt) && seen[key]) {
				return false
			}
			if at.After(lastAt) {
				lastAt, lastTimestamp = at, line.Timestamp
				seen = map[string]bool{}
			}
			seen[key] = true
			return true
		},
		subscribe: func(ctx context.Context, listener *runFeedListener[RunConsoleLine]) (func() error, error) {
			return runFollowRun(ctx, s.client.Events, runID, listener, func() (func() error, error) {
				return On(ctx, s.client.Events, TopicRunEvents, []string{runID}, func(frame ConsoleFrame, _ string) {
					listener.items([]RunConsoleLine{{Timestamp: runUnixTime(frame.Ts), Level: frame.Level, Message: frame.Message}})
				}, &OnOptions{OnReconnect: listener.gap, OnError: listener.fail, OnEnd: listener.closed})
			})
		},
	}
	return runFeedStream(ctx, spec, !o.HistoryOnly, o.PollInterval)
}

// ended reads once whether the run has ended.
func (s *RunsService) ended(ctx context.Context, runID string) (bool, error) {
	run, err := s.Get(ctx, runID)
	if err != nil {
		return false, err
	}
	return run != nil && IsRunTerminal(run.Status), nil
}

// runFollowRun subscribes a stream's topic (topic) and the run's status beside it, so that the stream ends with the
// run; it answers how to leave both. A function, not a method, because Go methods cannot take type parameters.
func runFollowRun[T any](ctx context.Context, events *EventsService, runID string, listener *runFeedListener[T], topic func() (func() error, error)) (func() error, error) {
	leaveTopic, err := topic()
	if err != nil {
		return nil, err
	}
	leaveStatus, err := On(ctx, events, TopicRunStatus, []string{runID}, func(frame RunStatusFrame, _ string) {
		if IsRunTerminal(frame.Status) {
			listener.ended()
		}
	}, &OnOptions{OnReconnect: listener.gap})
	if err != nil {
		_ = leaveTopic()
		return nil, err
	}
	return func() error { return errors.Join(leaveTopic(), leaveStatus()) }, nil
}

// runPointsOfSeries answers the points of stored series in step order, then by name.
func runPointsOfSeries(series []MetricSeriesView) []RunMetricPoint {
	var points []RunMetricPoint
	for _, one := range series {
		for _, point := range one.Points {
			points = append(points, RunMetricPoint{Name: one.Name, Step: point.Step, Value: point.Value, WallTime: point.WallTime})
		}
	}
	slices.SortStableFunc(points, func(a, b RunMetricPoint) int {
		if a.Step != b.Step {
			return a.Step - b.Step
		}
		return strings.Compare(a.Name, b.Name)
	})
	return points
}

// runPointsOfFrame answers the points of a pushed step, by name.
func runPointsOfFrame(frame MetricsFrame) []RunMetricPoint {
	wallTime := runUnixTime(frame.Ts)
	points := make([]RunMetricPoint, 0, len(frame.Values))
	for name, value := range frame.Values {
		points = append(points, RunMetricPoint{Name: name, Step: int(frame.Step), Value: value, WallTime: wallTime})
	}
	slices.SortFunc(points, func(a, b RunMetricPoint) int { return strings.Compare(a.Name, b.Name) })
	return points
}

// runUnixTime writes a time in Unix seconds as an ISO time.
func runUnixTime(seconds float64) string {
	return time.UnixMilli(int64(seconds*1000 + 0.5)).UTC().Format(runLineTime)
}

// runLineKey names a console line by its time, level and message.
func runLineKey(at, level, message string) string {
	return at + "\x00" + level + "\x00" + message
}
