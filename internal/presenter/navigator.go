package presenter

// Navigator is implemented by the ui and opens windows / controls the app lifecycle.
type Navigator interface {
	OpenPairForm(p *PairPresenter)
	OpenSchedule(p *SchedulePresenter)
	OpenOutput(pairID, title string, p *OutputPresenter) // reuses the pair's output tab if it is open
	OpenLogs(p *LogPresenter)
	OpenSettings(p *SettingsPresenter)
	Quit()
	Restart() // quit and start the executable again once the app has exited
}
