
service-run:
	@if [ -z "$$conn_string" ]; then echo "Set conn_string before running this target"; exit 1; fi; \
	go run main.go


some-target:
	export var=hello && printenv var
