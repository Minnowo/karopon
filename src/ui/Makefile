TAILWIND = tailwind

# only run npm inside a docker image if we're not inside a container already.
ifneq ($(wildcard /.dockerenv),)
NPM = npm
else
NODE_IMAGE = node:26-alpine
NPM = docker run --rm -t \
	--user "$(shell id -u):$(shell id -g)" \
	-p "5174:5173" \
	-e HOME=/tmp \
	-v "$(CURDIR):/ui" \
	-w /ui \
	$(NODE_IMAGE) npm
endif

install:
	$(NPM) install

generate:
	$(NPM) run build

format:
	$(NPM) run format
