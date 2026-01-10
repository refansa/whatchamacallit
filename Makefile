PACKAGE=whatchamacallit
AUTHOR="Muhammad Refansa Ali Muzky"

.PHONY: build run addlicense addlicense-check

build:
		go build -o bin/$(PACKAGE) .

run:
		go run .

addlicense:
		addlicense -c $(AUTHOR) -f LICENSE -l mit .

addlicense-check:
		addlicense -c $(AUTHOR) -f LICENSE -l mit -check .