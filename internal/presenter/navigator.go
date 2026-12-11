package presenter

// Navigator is implemented by the ui and opens windows / controls the app lifecycle.
type Navigator interface {
	OpenPairForm(p *PairPresenter)
	OpenSchedule(p *SchedulePresenter)
	OpenOutput(title string, p *OutputPresenter)
	OpenLogs(p *LogPresenter)
	OpenSettings(p *SettingsPresenter)
	Quit()
	Restart() // quit and start the executable again once the app has exited
}
