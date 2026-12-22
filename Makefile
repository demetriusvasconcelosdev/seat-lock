export DATABASE_URL ?= mysql://lab:localdemo@127.0.0.1:13306/lab
export NEXT_TELEMETRY_DISABLED := 1
export KAFKAJS_NO_PARTITIONER_WARNING := 1
.PHONY: setup test core service web integration
setup:
	cd partners && npm ci
	cd partners && npx prisma generate && npx prisma db push --skip-generate
	cd partners && npm run build
	cd tickets && go build -o ../bin/tickets .
	cd frontend && npm ci && npm run build
test:
	cd tickets && go test ./...
	cd partners && npm test
core:
	./bin/tickets
service:
	node partners/dist/main.js
web:
	cd frontend && npm start
integration:
	python3 integration.py
