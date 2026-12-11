package inputs

// SplitMenuForTest exposes the split chevron's menu to the external tests.
func (bg *ButtonGroup) SplitMenuForTest() *Menu { return bg.overflowMenu }
