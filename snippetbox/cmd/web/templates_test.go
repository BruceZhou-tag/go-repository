package main

import (
	"testing"
	"time"

	"snippetbox/internal/assert"
)

func TestHumanDate(t *testing.T) {
	tests := []struct {
		name string
		tm   time.Time
		want string
	}{
		{
			name: "UTC",
			tm:   time.Date(2024, 3, 17, 10, 15, 0, 0, time.UTC),
			want: "2024-03-17 10:15:00",
		},
		{
			name: "Empty",
			tm:   time.Time{},
			want: "",
		},
		{
			name: "CET", //CET中欧时间，比UTC快一小时
			tm:   time.Date(2024, 3, 17, 10, 15, 0, 0, time.FixedZone("CET", 1*60*60)),
			want: "2024-03-17 09:15:00",
		},
		{
			name: "Shanghai",
			tm:   time.Date(2024, 3, 17, 10, 15, 0, 0, time.Local),
			want: "2024-03-17 02:15:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hd := humanDate(tt.tm)

			// if hd != tt.want {
			// 	t.Errorf("got %q; want %q", hd, tt.want)
			// }

			assert.Equal(t, hd, tt.want)
		})
	}
}
