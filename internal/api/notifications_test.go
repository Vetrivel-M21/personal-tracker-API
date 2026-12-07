package api

import "testing"

func TestParseHHMMMinutes(t *testing.T) {
	m, ok := parseHHMMMinutes("07:30")
	if !ok || m != 450 {
		t.Fatalf("expected 450 true, got %d %v", m, ok)
	}
	if _, ok := parseHHMMMinutes("25:00"); ok {
		t.Fatalf("expected invalid hour to fail")
	}
	if _, ok := parseHHMMMinutes("7:30"); ok {
		t.Fatalf("expected non-padded HH:MM to fail")
	}
}

func TestIsWithinQuietHours(t *testing.T) {
	start, _ := parseHHMMMinutes("22:30")
	end, _ := parseHHMMMinutes("06:30")

	if !isWithinQuietHours(23*60, start, end) {
		t.Fatalf("23:00 should be inside overnight quiet hours")
	}
	if !isWithinQuietHours(2*60, start, end) {
		t.Fatalf("02:00 should be inside overnight quiet hours")
	}
	if isWithinQuietHours(12*60, start, end) {
		t.Fatalf("12:00 should be outside overnight quiet hours")
	}
}

func TestIsScheduledMinuteWindow(t *testing.T) {
	target, _ := parseHHMMMinutes("07:30")
	if !isScheduledMinuteWindow(7*60+30, target, 15) {
		t.Fatalf("exact target minute should match")
	}
	if !isScheduledMinuteWindow(7*60+44, target, 15) {
		t.Fatalf("minute within 15m window should match")
	}
	if isScheduledMinuteWindow(7*60+45, target, 15) {
		t.Fatalf("minute at +15m boundary should not match")
	}
	if isScheduledMinuteWindow(7*60+25, target, 15) {
		t.Fatalf("minute before target should not match")
	}
}
