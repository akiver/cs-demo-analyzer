package cs2

import (
	"github.com/akiver/cs-demo-analyzer/internal/modelaccess"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	events "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
	st "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/sendtables"
)

func createRenownAnalyzer(analyzer *Analyzer) {
	parser := analyzer.parser
	match := analyzer.match
	modelaccess.SetGameModeStr(match, constants.GameModeStrCompetitive)
	matchStarted := false
	isGamePaused := false

	analyzer.matchStarted = func() bool {
		return matchStarted
	}

	parser.On(func(events.DataTablesParsed) {
		parser.ServerClasses().FindByName("CCSGameRulesProxy").OnEntityCreated(func(entity *st.Entity) {
			entity.Property("m_pGameRules.m_bTechnicalTimeOut").OnUpdate(func(val st.PropertyValue) {
				isGamePaused = val.Bool()
			})
		})
	})

	parser.On(func(event events.PlayerConnect) {
		if isGamePaused {
			analyzer.createOrUpdatePlayerEconomy(event.Player)
		}
	})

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
