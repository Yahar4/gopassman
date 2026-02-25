run:
	go run gopassman/main.go

build:
	go build -o gopassman

gl: 
	git --no-pager log --oneline --graph
