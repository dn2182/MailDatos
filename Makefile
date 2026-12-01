.PHONY: deploy

ARCH    ?= amd64
VERSION ?= deploy

deploy:
	$(MAKE) -C api deploy ARCH="$(ARCH)" VERSION="$(VERSION)"
