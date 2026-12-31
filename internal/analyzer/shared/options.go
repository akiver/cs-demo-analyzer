package shared

import "github.com/akiver/cs-demo-analyzer/pkg/api/constants"

// AnalyzeOptions are the options of the analyzers.
type AnalyzeOptions struct {
	Source           constants.DemoSource
	IncludePositions bool
	// Folder containing the <map>.tri files, see api.AnalyzeDemoOptions.
	MapGeometryDir string
	// Stores the positions of the rounds that are over in a temporary file instead of keeping them in memory.
	SpoolPositions bool
}
