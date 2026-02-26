.PHONY: run-pre run-post

## run-pre: run the pre-refactor application (The Problem)
run-pre:
	@echo 'Running Pre-Refactor demo...'
	@go run ./pre-refactor/main.go

## run-post: run the post-refactor application (The Solution)
run-post:
	@echo 'Running Post-Refactor demo with flags...'
	@go run ./post-refactor/*.go -addr=":4000"