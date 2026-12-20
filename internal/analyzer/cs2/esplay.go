package cs2

import (
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
)

func createEsplayAnalyzer(analyzer *Analyzer) {
	parser := analyzer.parser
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
