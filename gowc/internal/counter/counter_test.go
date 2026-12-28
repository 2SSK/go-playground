package counter

import "testing"

func TestCount(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Stats
	}{
		{
			name:  "empty input",
			input: "",
			want:  Stats{},
		},
		{
			name:  "simple sentence",
			input: "hello world\n",
			want: Stats{
				Lines: 1,
				Words: 2,
				Bytes: 12,
				Runes: 12,
			},
		},
		{
			name:  "multiple lines",
			input: "hello\nworld\n",
			want: Stats{
				Lines: 2,
				Words: 2,
				Bytes: 12,
				Runes: 12,
			},
		},
		{
			name:  "unicode characters",
			input: "hello 世界",
			want: Stats{
				Lines: 0,
				Words: 2,
				Bytes: 12,
				Runes: 8,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Count(tt.input)

			if got != tt.want {
				t.Errorf("Count() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
