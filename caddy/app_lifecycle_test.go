package caddy

import (
	"testing"

	"github.com/dunglas/frankenphp"
	"github.com/stretchr/testify/require"
)

func isolateRegisteredExtensionOptions(t *testing.T) {
	t.Helper()

	registeredExtensionOptionsMU.Lock()
	saved := append([]frankenphp.Option(nil), registeredExtensionOptions...)
	registeredExtensionOptions = nil
	registeredExtensionOptionsMU.Unlock()

	t.Cleanup(func() {
		registeredExtensionOptionsMU.Lock()
		registeredExtensionOptions = saved
		registeredExtensionOptionsMU.Unlock()
	})
}

func registeredExtensionOptionsLen() int {
	registeredExtensionOptionsMU.RLock()
	defer registeredExtensionOptionsMU.RUnlock()

	return len(registeredExtensionOptions)
}

func TestRegisterWorkersSurvivesFrankenPHPAppStop(t *testing.T) {
	isolateRegisteredExtensionOptions(t)

	RegisterWorkers("test-extension-worker", "../testdata/worker-with-counter.php", 1)
	require.Equal(t, 1, registeredExtensionOptionsLen())

	require.NoError(t, (&FrankenPHPApp{}).Stop())
	require.Equal(t, 1, registeredExtensionOptionsLen())
}

func TestExtensionWorkerOptionsSurviveStartStopStartPreparation(t *testing.T) {
	isolateRegisteredExtensionOptions(t)

	RegisterWorkers("test-extension-worker-start-stop-start", "../testdata/worker-with-counter.php", 1)

	app := &FrankenPHPApp{opts: []frankenphp.Option{frankenphp.WithContext(t.Context())}}
	app.resetAndAppendRegisteredExtensionOptions()
	require.Len(t, app.opts, 2)

	require.NoError(t, app.Stop())
	app.resetAndAppendRegisteredExtensionOptions()
	require.Len(t, app.opts, 2)
	require.Equal(t, 1, registeredExtensionOptionsLen())
}
