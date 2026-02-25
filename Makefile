.PHONY: run
run:
	@echo  'Running application on port 4000…'
	@go run ./cmd/api -port=4000 -env=production