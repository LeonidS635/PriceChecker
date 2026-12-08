package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApp_StartServer(t *testing.T) {
	t.Parallel()

	t.Run("propagates_listener_error", func(t *testing.T) {
		t.Parallel()

		a := newTestApp(t, nil)
		require.NoError(t, a.srv.listener.Close())
		// bufconn's closed-listener error is unexported; obtain it from Accept.
		_, wantErr := a.srv.listener.Accept()
		require.Error(t, wantErr)

		err := a.startServer(a.srv)

		assert.ErrorIs(t, err, wantErr)
	})

	t.Run("ignores_already_stopped_server", func(t *testing.T) {
		t.Parallel()

		a := newTestApp(t, nil)
		a.srv.stop()

		err := a.startServer(a.srv)

		assert.NoError(t, err)
	})
}
