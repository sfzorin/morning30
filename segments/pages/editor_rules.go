package pages

import "morning30/internal/content"

// EditProgramList changes one list of a program by the day editor's rule:
// "warmup" and "cooldown" are the lists the days share, "day-warmup", "day"
// and "day-cooldown" are the parts of one day. The phone app edits programs
// by the same rule; cmd/appcontent records what this one gives so the app's
// tests can compare.
func EditProgramList(p *content.Resolved, day int, target string, change func([]content.RItem) []content.RItem) {
	editProgramList(p, day, target, change)
}

// SlotForTarget is the part of the workout the exercises of an editor list
// belong to.
func SlotForTarget(target string) content.Slot { return slotForTarget(target) }
