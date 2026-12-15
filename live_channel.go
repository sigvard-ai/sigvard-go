package sigvard

import "sync"

// liveChannel holds the live connections of one client: at most one per hub, made on the first subscription to one
// of its topics.
type liveChannel struct {
	settings hubConnectionConfig
	baseURL  string
	hubURLs  map[string]string

	mu   sync.Mutex
	hubs map[LiveHub]*hubConnection
}

// hub answers the connection to hub, made (not yet opened) when there is none.
func (l *liveChannel) hub(hub LiveHub) *hubConnection {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hubs == nil {
		l.hubs = map[LiveHub]*hubConnection{}
	}
	connection := l.hubs[hub]
	if connection == nil {
		config := l.settings
		config.url = hubURL(l.baseURL, hub, l.hubURLs)
		connection = newHubConnection(config)
		l.hubs[hub] = connection
	}
	return connection
}

// openHubs answers the hubs with a connection open now.
func (l *liveChannel) openHubs() []LiveHub {
	l.mu.Lock()
	defer l.mu.Unlock()
	var open []LiveHub
	for hub, connection := range l.hubs {
		if connection.connected() {
			open = append(open, hub)
		}
	}
	return open
}

// close closes every connection at once and waits for them.
func (l *liveChannel) close() {
	l.mu.Lock()
	connections := l.hubs
	l.hubs = nil
	l.mu.Unlock()
	var wait sync.WaitGroup
	for _, connection := range connections {
		wait.Add(1)
		go func() {
			defer wait.Done()
			connection.close()
		}()
	}
	wait.Wait()
}
