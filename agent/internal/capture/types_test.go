package capture

import "testing"

func TestFitDimensions(t *testing.T) {
	tests := []struct {
		sw, sh, mw, mh int
		ww, wh         int
	}{
		{1920, 1080, 1920, 1080, 1920, 1080},
		{2560, 1440, 1920, 1080, 1920, 1080},
		{3840, 2160, 1280, 720, 1280, 720},
		{1366, 768, 1920, 1080, 1366, 768},
		{1365, 767, 1920, 1080, 1364, 766},
	}
	for _, tc := range tests {
		gw, gh := FitDimensions(tc.sw, tc.sh, tc.mw, tc.mh)
		if gw != tc.ww || gh != tc.wh {
			t.Errorf("FitDimensions(%d,%d,%d,%d) = (%d,%d), want (%d,%d)",
				tc.sw, tc.sh, tc.mw, tc.mh, gw, gh, tc.ww, tc.wh)
		}
		if gw%2 != 0 || gh%2 != 0 {
			t.Errorf("dimensions must be even: %dx%d", gw, gh)
		}
	}
}
