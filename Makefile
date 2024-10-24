all: build/RoommateDashboard build/dist/*

run: all
	./build/RoommateDashboard

clean:
	rm -rf build

build/dist/*: $(shell find frontend/roommate-dashboard/ -type f)
	cd frontend/roommate-dashboard && npm run build
	mkdir -p build/dist && cp -r frontend/roommate-dashboard/dist/* build/dist/

build/RoommateDashboard: backend/*.go
	go build -o build/RoommateDashboard backend/*.go

