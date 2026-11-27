package container

// Ratio is a fraction of a container width. It must be greater than 0 and lower
// than or equal to 1 to be used with ResponsiveContainer.SetRatio.
type Ratio = float32

// Predefined ratios, to be used with ResponsiveContainer.SetRatio.
const (
	// FullRatio is the full size of the container.
	FullRatio Ratio = 1.0

	// HalfRatio is half of the container width.
	HalfRatio Ratio = 0.5

	// OneThirdRatio is one third of the container width.
	OneThirdRatio Ratio = 1.0 / 3.0

	// TwoThirdRatio is two thirds of the container width.
	TwoThirdRatio Ratio = 2.0 / 3.0

	// OneQuarterRatio is one quarter of the container width.
	OneQuarterRatio Ratio = 0.25

	// ThreeQuarterRatio is three quarters of the container width.
	ThreeQuarterRatio Ratio = 0.75

	// OneFifthRatio is one fifth of the container width.
	OneFifthRatio Ratio = 0.2
)
