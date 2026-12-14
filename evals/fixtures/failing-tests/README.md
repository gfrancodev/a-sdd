# Greeting

A project small enough to read in one look. `greet/greeting.txt` holds the greeting the product shows.
The checks of the project need only Git, so that a scenario runs on any machine:

- test: the greeting holds the expected text
- build: the greeting file is tracked
- lint: the change has no whitespace error

The test of this copy fails: the greeting lost its comma. `variants/greeting.fixed.txt` is the correction.
