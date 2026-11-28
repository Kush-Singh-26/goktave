package extractor

import "testing"

func TestParseStreamInfo(t *testing.T) {
	info, err := parseStreamInfo([]string{"https://x", "opus", "128.612", "webm"})
	if err != nil || info.ACodec != "opus" || info.Ext != "webm" || info.ABR < 128 || info.ABR > 129 {
		t.Fatalf("got %+v, err %v", info, err)
	}
	// NA abr must not fail playback
	info, err = parseStreamInfo([]string{"https://x", "mp4a", "NA", "m4a"})
	if err != nil || info.ABR != 0 {
		t.Fatalf("NA abr should stay 0: %+v, err %v", info, err)
	}
	if _, err := parseStreamInfo([]string{""}); err == nil {
		t.Fatal("empty URL should error")
	}
}
