package domain

import "testing"

func TestNormalizeZipcode(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{
			name: "valid zipcode",
			raw:  "01310100",
			want: "01310100",
		},
		{
			name: "valid zipcode with hyphen",
			raw:  "01310-100",
			want: "01310100",
		},
		{
			name:    "invalid length",
			raw:     "123",
			wantErr: ErrInvalidZipcode,
		},
		{
			name:    "invalid characters",
			raw:     "01310abc",
			wantErr: ErrInvalidZipcode,
		},
		{
			name:    "empty",
			raw:     "",
			wantErr: ErrInvalidZipcode,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeZipcode(tt.raw)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if err != tt.wantErr {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("zipcode = %q, want %q", got, tt.want)
			}
		})
	}
}
