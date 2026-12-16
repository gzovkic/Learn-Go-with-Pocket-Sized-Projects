/*
	Package pocketlog exposes an API to log your work.

	First, instantiate a logger with pocketlog.New, and giving it a threshold level.
	Messages of lesser criticality won't be logged.

	sharing the logger is the responsibilitiy of the caller.

	The logger can be called to log messages on five levels:
	- Debug
	- Info
	- Error
	- Warn
	- Fatal
*/
package pocketlog