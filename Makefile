build:
	go build -o ./bin/conmanctl ./conmanctl
	go build -o ./bin/conmand ./conmand

clean:
	rm ./bin/conmanctl ./bin/conmand