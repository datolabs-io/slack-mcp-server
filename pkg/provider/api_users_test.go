package provider

import (
	"context"
	"errors"
	"testing"

	"github.com/korotovsky/slack-mcp-server/pkg/provider/edge"
)

// failingConnectAPI is fakeUsersAPI whose Slack Connect lookup (the Edge API
// ClientUserBoot call) fails, as it does for bot tokens and some workspaces.
type failingConnectAPI struct {
	*fakeUsersAPI
}

func (f *failingConnectAPI) ClientUserBoot(ctx context.Context) (*edge.ClientUserBootResponse, error) {
	return nil, errors.New("missing_argument")
}

// A failing Slack Connect lookup must not discard the users.list roster that
// was already fetched (regression test for issue #350).
func TestFetchAndStoreUsers_SlackConnectErrorNonFatal(t *testing.T) {
	srv := &usersServer{totalPages: 2, usersPerPage: 3, fail500OnPage: -1}
	ap, _, ts := newTestProvider(t, srv)
	defer ts.Close()
	ap.client = &failingConnectAPI{ap.client.(*fakeUsersAPI)}

	if err := ap.fetchAndStoreUsers(context.Background()); err != nil {
		t.Fatalf("a Slack Connect failure should be non-fatal, got: %v", err)
	}

	snap := ap.usersSnapshot.Load()
	if snap == nil || len(snap.Users) != 6 {
		t.Fatalf("expected the 6 users from users.list in the snapshot, got %v", snap)
	}
}
