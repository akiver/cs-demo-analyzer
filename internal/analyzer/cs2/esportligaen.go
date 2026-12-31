package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

func createEsportligaenAnalyzer(analyzer *Analyzer) {
	parser := analyzer.parser
	match := analyzer.match
	modelaccess.SetGameModeStr(match, constants.GameModeStrCompetitive)
	matchStarted := false

	analyzer.matchStarted = func() bool {
		return matchStarted
	}

	parser.On(func(event events.MatchStartedChanged) {
		matchStarted = event.NewIsStarted
		if matchStarted {
			analyzer.processMatchStart()
		}
	})

	parser.On(analyzer.defaultRoundFreezetimeChangedHandler)

	parser.On(analyzer.defaultRoundStartHandler)

	parser.On(analyzer.defaultRoundEndOfficiallyHandler)

	parser.On(analyzer.defaultAnnouncementWinPanelMatchHandler)
}
