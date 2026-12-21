package wifi_test

import (
	"errors"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/kstudilova/task-6/internal/wifi"
)

func TestGetNames(t *testing.T) {
	interfaces := []*wifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, nil).Once()

	wifiService := service.New(handle)

	names, err := wifiService.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)
}

func TestGetNamesError(t *testing.T) {
	expectedErr := errors.New("wifi unavailable")

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, expectedErr).Once()

	wifiService := service.New(handle)

	names, err := wifiService.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
}

func TestGetNamesEmpty(t *testing.T) {
	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

	wifiService := service.New(handle)

	names, err := wifiService.GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
}
