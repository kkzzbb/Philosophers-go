package config

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Config
		wantErr bool
	}{
		{
			name: "defaults",
			args: []string{},
			want: Config{
				NumPhilos:   5,
				TimeToDie:   800 * time.Millisecond,
				TimeToEat:   200 * time.Millisecond,
				TimeToSleep: 200 * time.Millisecond,
				MaxMeals:    0,
			},
		},
		{
			name: "custom valid flags",
			args: []string{"-n", "3", "-die", "500ms", "-eat", "100ms", "-sleep", "100ms", "-meals", "4"},
			want: Config{
				NumPhilos:   3,
				TimeToDie:   500 * time.Millisecond,
				TimeToEat:   100 * time.Millisecond,
				TimeToSleep: 100 * time.Millisecond,
				MaxMeals:    4,
			},
		},
		{
			name: "zero philosophers",
			args: []string{"-n", "0"},
			wantErr: true,
		},
		{
			name: "negative duration",
			args: []string{"-eat", "-10ms"},
			wantErr: true,
		},
		{
			name: "negative meals",
			args: []string{"-meals", "-1"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.args)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("Parse() = %v, want %v", got, tc.want)
			}
		})
	}
}