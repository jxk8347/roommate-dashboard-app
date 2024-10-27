all: build/RoommateDashboard build/dist/*

run: all
	./build/RoommateDashboard

clean:
	rm -rf build
	rm -rf frontend/roommate-dashboard/node_modules

build/dist/*: $(shell find frontend/roommate-dashboard/ -type f) frontend/roommate-dashboard/node_modules
	cd frontend/roommate-dashboard && npm run build
	mkdir -p build/dist && cp -r frontend/roommate-dashboard/dist/* build/dist/

frontend/roommate-dashboard/node_modules: frontend/roommate-dashboard/package.json
	cd frontend/roommate-dashboard && npm install

build/RoommateDashboard: backend/*.go
	cd backend && go build -o ../build/RoommateDashboard

