package main

import "testing"

func TestTrayRequest(t *testing.T) {
	for _, test := range []struct {
		args   []string
		hidden bool
	}{
		{nil, false}, {[]string{"Relais.exe"}, false}, {[]string{"Relais.exe", "-tray"}, true}, {[]string{"--tray"}, true}, {[]string{"C:/tray/Relais.exe"}, false},
	} {
		if startInTray(test.args, false) {
			t.Errorf("disabled tray hid window with %q", test.args)
		}
		if startInTray(test.args, true) != test.hidden {
			t.Errorf("trayRequested(%q), want %v", test.args, test.hidden)
		}
	}
}
