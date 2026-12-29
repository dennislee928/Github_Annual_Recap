.PHONY: recap render all clean

recap:
	go run ./cmd/recap --user $(or $(RECAP_USER),dennislee928) --year $(or $(YEAR),0) --tz Asia/Taipei

render:
	cd web && npm install && npx playwright install chromium && npm run render

all: recap render

clean:
	rm -rf web/out web/recap.json
