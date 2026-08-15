package domain

import "testing"

func TestJobGetSalaryRange(t *testing.T) {
	tests := []struct {
		name string
		job  Job
		want string
	}{
		{
			name: "no salary",
			job:  Job{},
			want: "N/A",
		},
		{
			name: "salary present",
			job: Job{
				SalaryRaw: &SalaryRaw{
					Currency: "USD",
					Value: SalaryValue{
						MinValue: 100000,
						MaxValue: 150000,
						UnitText: "YEAR",
					},
				},
			},
			want: "USD 100000 - 150000 (YEAR)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.job.GetSalaryRange(); got != tt.want {
				t.Errorf("GetSalaryRange() = %q, want %q", got, tt.want)
			}
		})
	}
}
