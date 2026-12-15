package sim

// The engine's closed vocabularies kept as codes in the state encoding: each
// a named type, its constants beside the code that uses them.

// restoreMode is a restore's mode, by its code in the encoding.
type restoreMode uint8

// restorePhase is a phase of a restore, by its code in the encoding.
type restorePhase uint8

// runOutcome is the outcome of a run, by its code in the encoding.
type runOutcome uint8

// copyTest is the test state of a copy, by its code in the encoding.
type copyTest uint8

// transferPhase is a phase of a transfer, by its code in the encoding.
type transferPhase uint8

// lineKind is a kind of line a transfer crosses.
type lineKind uint8

// recoveryKind is the recovery in progress on a box, by its code in the
// encoding.
type recoveryKind uint8

// brokenPhase is the state of a backup_broken event, by its code in the
// encoding.
type brokenPhase uint8
