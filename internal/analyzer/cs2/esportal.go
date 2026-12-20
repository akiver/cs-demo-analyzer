package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

func createEsportalAnalyzer(analyzer *Analyzer) {
	match := analyzer.match
	modelaccess.SetGameModeStr(match, constants.GameModeStrCompetitive)
	parser := analyzer.parser
	isMatchStarted := false

	analyzer.matchStarted = func() bool {
		return isMatchStarted
	}

	parser.On(func(event events.MatchStartedChanged) {
		if !event.OldIsStarted && event.NewIsStarted {
			isMatchStarted = true
			analyzer.processMatchStart()
		}
	})

	parser.On(analyzer.defaultRoundFreezetimeChangedHandler)

	parser.On(analyzer.defaultRoundStartHandler)

	parser.On(analyzer.defaultRoundEndOfficiallyHandler)

	parser.On(analyzer.defaultAnnouncementWinPanelMatchHandler)
}
