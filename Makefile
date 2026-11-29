.PHONY: clean
clean:
	find . -type f -name 'day*' -mindepth 2 -maxdepth 2 -exec bash -c 'echo rm "{}" && rm "{}"' ';'
