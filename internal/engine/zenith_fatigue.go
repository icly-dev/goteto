package engine

type zenithFatigueActionKind int

const (
	zenithFatigueUnclearable zenithFatigueActionKind = iota
	zenithFatigueReceiveMultiplier
	zenithFatigueGraceStillMessy
	zenithFatigueMaxMessy
	zenithFatigueMessiness
	zenithFatigueRerollColumn
)

type zenithFatigueAction struct {
	kind  zenithFatigueActionKind
	value float64
}

func zenithFatigueFor(mod string) map[int64][]zenithFatigueAction {
	switch mod {
	case "expert_reversed":
		return zenithFatigueRevEx
	case "duo_reversed":
		return zenithFatigueRevDuo
	}
	return zenithFatigueDefault
}

func (e *Engine) applyZenithFatigue() {
	for _, action := range zenithFatigueFor(e.cfg.ZenithMod)[int64(e.frame)] {
		e.applyZenithFatigueAction(action)
	}
}

func (e *Engine) applyZenithFatigueAction(action zenithFatigueAction) {
	switch action.kind {
	case zenithFatigueUnclearable:
		e.pushUnclearableLine()
	case zenithFatigueReceiveMultiplier:
		scale := 1.0
		if e.cfg.ZenithVolatile {
			scale = 2
			if e.cfg.ZenithMod == "volatile_reversed" {
				scale = 3
			}
		}
		e.zenith.receiveMultiplier += action.value * scale
	case zenithFatigueGraceStillMessy:
		e.garbage.gracestillmessy = true
	case zenithFatigueMaxMessy:
		e.zenith.maxMessy = true
	case zenithFatigueMessiness:
		e.garbage.config.messiness.Change = 2.5 * action.value
		e.garbage.config.messiness.Within = action.value
	case zenithFatigueRerollColumn:
		e.garbage.nextColumn()
	}
}

var zenithFatigueDefault = map[int64][]zenithFatigueAction{
	28800: {{kind: zenithFatigueUnclearable}},
	28830: {{kind: zenithFatigueUnclearable}},
	32400: {{kind: zenithFatigueReceiveMultiplier, value: 0.25}},
	36000: {{kind: zenithFatigueUnclearable}},
	36030: {{kind: zenithFatigueUnclearable}},
	36060: {{kind: zenithFatigueUnclearable}},
	39600: {{kind: zenithFatigueReceiveMultiplier, value: 0.25}},
	43200: {{kind: zenithFatigueUnclearable}},
	43230: {{kind: zenithFatigueUnclearable}},
	43260: {{kind: zenithFatigueUnclearable}},
	43310: {{kind: zenithFatigueUnclearable}},
	43360: {{kind: zenithFatigueUnclearable}},
}

var zenithFatigueRevEx = map[int64][]zenithFatigueAction{
	21600: {{kind: zenithFatigueGraceStillMessy}},
	25200: {{kind: zenithFatigueReceiveMultiplier, value: 0.25}},
	28800: {{kind: zenithFatigueUnclearable}},
	28830: {{kind: zenithFatigueUnclearable}},
	28860: {{kind: zenithFatigueUnclearable}},
	32400: {{kind: zenithFatigueReceiveMultiplier, value: 0.25}},
	36000: {{kind: zenithFatigueUnclearable}},
	36030: {{kind: zenithFatigueUnclearable}},
	36060: {{kind: zenithFatigueUnclearable}},
	36110: {{kind: zenithFatigueUnclearable}},
	36160: {{kind: zenithFatigueUnclearable}},
	39600: {{kind: zenithFatigueMaxMessy}},
	43200: {{kind: zenithFatigueUnclearable}},
	43230: {{kind: zenithFatigueUnclearable}},
	43260: {{kind: zenithFatigueUnclearable}},
	43310: {{kind: zenithFatigueUnclearable}},
	43360: {{kind: zenithFatigueUnclearable}},
	43420: {{kind: zenithFatigueUnclearable}},
	43480: {{kind: zenithFatigueUnclearable}},
	43550: {{kind: zenithFatigueUnclearable}},
	43620: {{kind: zenithFatigueUnclearable}},
	43700: {{kind: zenithFatigueUnclearable}},
	43780: {{kind: zenithFatigueUnclearable}},
	43850: {{kind: zenithFatigueUnclearable}},
}

var zenithFatigueRevDuo = map[int64][]zenithFatigueAction{
	3600:  {{kind: zenithFatigueMessiness, value: 0.05}},
	5400:  {{kind: zenithFatigueMessiness, value: 0.15}},
	7200:  {{kind: zenithFatigueMessiness, value: 0.3}},
	9000:  {{kind: zenithFatigueMessiness, value: 0.2}, {kind: zenithFatigueRerollColumn}},
	10800: {{kind: zenithFatigueMessiness, value: 0}, {kind: zenithFatigueRerollColumn}},
	12600: {{kind: zenithFatigueMessiness, value: 0.1}},
	14400: {{kind: zenithFatigueMessiness, value: 0.25}},
	18000: {{kind: zenithFatigueMessiness, value: 0.1}, {kind: zenithFatigueRerollColumn}},
	19800: {{kind: zenithFatigueUnclearable}},
	19830: {{kind: zenithFatigueUnclearable}},
	19860: {{kind: zenithFatigueUnclearable}},
	19910: {{kind: zenithFatigueUnclearable}},
	21600: {{kind: zenithFatigueMessiness, value: 0.3}},
	23400: {{kind: zenithFatigueMessiness, value: 0.4}},
	25200: {{kind: zenithFatigueMessiness, value: 0.5}},
	27000: {{kind: zenithFatigueMessiness, value: 0.6}},
	28800: {{kind: zenithFatigueReceiveMultiplier, value: 0.25}},
	34200: {{kind: zenithFatigueMessiness, value: 0.2}, {kind: zenithFatigueRerollColumn}},
	36000: {{kind: zenithFatigueMessiness, value: 0.1}, {kind: zenithFatigueRerollColumn}},
	37800: {{kind: zenithFatigueUnclearable}},
	37830: {{kind: zenithFatigueUnclearable}},
	37860: {{kind: zenithFatigueUnclearable}},
	37910: {{kind: zenithFatigueUnclearable}},
	37960: {{kind: zenithFatigueUnclearable}},
	38020: {{kind: zenithFatigueUnclearable}},
	38080: {{kind: zenithFatigueUnclearable}},
	38150: {{kind: zenithFatigueUnclearable}},
	38220: {{kind: zenithFatigueUnclearable}},
	38300: {{kind: zenithFatigueUnclearable}},
	38380: {{kind: zenithFatigueUnclearable}},
	38450: {{kind: zenithFatigueUnclearable}},
}
