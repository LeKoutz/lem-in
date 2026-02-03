package parser

import (
	"testing"
)

func TestValidateFile(t *testing.T) {
	tests := []struct {
		name      string
		filepath  string
		expectErr bool
		expectedOutput string
	}{
		{
			name:      "Valid file",
			filepath:  "../Examples/example00.txt",
			expectErr: false,
			expectedOutput: `4` + "\n" +
							`##start` + "\n" +
							`0 0 3` + "\n" +
							`2 2 5` + "\n" +
							`3 4 0` + "\n" +
							`##end` + "\n" +
							`1 8 3` + "\n" +
							`0-2` + "\n" +
							`2-3` + "\n" +
							`3-1` + "\n",
		},
		{
			name:      "Invalid ants",
			filepath:  "../Examples/invalid_ants.txt",
			expectErr: true,
			expectedOutput: "Error: invalid number of ants",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := ValidateFile(tt.filepath)
			if tt.expectErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Did not expect error but got: %v", err)
				}
				if output != tt.expectedOutput {
					t.Errorf("Expected output:\n%v\nGot:\n%v", tt.expectedOutput, output)
				}
			}
		})
	}
}
