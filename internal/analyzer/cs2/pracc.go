package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
)

func createPraccAnalyzer(analyzer *Analyzer) {
	match := analyzer.match
	modelaccess.SetGameModeStr(match, constants.GameModeStrCompetitive)
	parser := analyzer.parser
	matchStarted := true // PRACC servers start demo recording only when the match really starts

	analyzer.matchStarted = func() bool {
		return matchStarted
	}

	parser.On(analyzer.defaultRoundStartHandler)
	parser.On(analyzer.defaultRoundFreezetimeChangedHandler)
	parser.On(analyzer.defaultRoundEndOfficiallyHandler)
	parser.On(analyzer.defaultAnnouncementWinPanelMatchHandler)
}
