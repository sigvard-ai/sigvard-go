package sigvard

import "context"

// The methods of client.Notices, the Go form of the TypeScript SDK's NoticesResource. Billing
// notices live in client.Billing.Notices.

// List answers the organization's run notices, newest first (params may be nil).
func (s *NoticesService) List(ctx context.Context, params *GetOrganizationRunNoticesParams, opts ...RequestOption) (*RunNoticesView, error) {
	var p GetOrganizationRunNoticesParams
	if params != nil {
		p = *params
	}
	return s.client.Raw.GetOrganizationRunNotices(ctx, p, opts...)
}

// Mark marks one notice read or unread.
func (s *NoticesService) Mark(ctx context.Context, noticeID string, read bool, opts ...RequestOption) error {
	return s.client.Raw.MarkOrganizationRunNotice(ctx, MarkOrganizationRunNoticeParams{NoticeID: noticeID, Read: readOrUnread(read)}, opts...)
}

// MarkAllRead marks every notice read.
func (s *NoticesService) MarkAllRead(ctx context.Context, opts ...RequestOption) error {
	return s.client.Raw.MarkAllOrganizationRunNoticesRead(ctx, opts...)
}

// Mark marks one of a run's notifications read or unread.
func (s *NoticesRunService) Mark(ctx context.Context, runID, key string, read bool, opts ...RequestOption) error {
	if read {
		return s.client.Raw.MarkRunNotificationRead(ctx, MarkRunNotificationReadParams{ID: runID, Key: key}, opts...)
	}
	return s.client.Raw.MarkRunNotificationUnread(ctx, MarkRunNotificationUnreadParams{ID: runID, Key: key}, opts...)
}

// MarkAllRead marks every notification of a run read.
func (s *NoticesRunService) MarkAllRead(ctx context.Context, runID string, opts ...RequestOption) error {
	return s.client.Raw.MarkAllRunNotificationsRead(ctx, MarkAllRunNotificationsReadParams{ID: runID}, opts...)
}

// Get answers the caller's notification settings.
func (s *NoticesSettingsService) Get(ctx context.Context, opts ...RequestOption) (*PersonNotificationSettingsView, error) {
	return s.client.Raw.GetNotificationSettings(ctx, opts...)
}

// Set sets which kinds the caller gets by e-mail and by browser push.
func (s *NoticesSettingsService) Set(ctx context.Context, body SetNotificationSettingsRequest, opts ...RequestOption) error {
	return s.client.Raw.SetNotificationSettings(ctx, SetNotificationSettingsParams{Body: &body}, opts...)
}

// TestEmail sends a test e-mail to the caller and answers where it went.
func (s *NoticesSettingsService) TestEmail(ctx context.Context, opts ...RequestOption) (*TestEmailView, error) {
	return s.client.Raw.SendTestEmail(ctx, opts...)
}

// BrowserPush answers whether browser push is available, its public key, and how many of the caller's browsers are
// subscribed.
func (s *NoticesSettingsService) BrowserPush(ctx context.Context, opts ...RequestOption) (*BrowserPushView, error) {
	return s.client.Raw.GetBrowserPush(ctx, opts...)
}

// SubscribeBrowserPush subscribes a browser to push, with its push subscription's Endpoint, P256dh and Auth.
func (s *NoticesSettingsService) SubscribeBrowserPush(ctx context.Context, body SubscribeBrowserPushRequest, opts ...RequestOption) error {
	return s.client.Raw.SubscribeBrowserPush(ctx, SubscribeBrowserPushParams{Body: &body}, opts...)
}

// UnsubscribeBrowserPush unsubscribes the browser of that push Endpoint.
func (s *NoticesSettingsService) UnsubscribeBrowserPush(ctx context.Context, body UnsubscribeBrowserPushRequest, opts ...RequestOption) error {
	return s.client.Raw.UnsubscribeBrowserPush(ctx, UnsubscribeBrowserPushParams{Body: &body}, opts...)
}
