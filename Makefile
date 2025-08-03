target := mgit
SRCS := mgit.go color.go

all: amd64 arm64

amd64: $(SRCS)
	mkdir -p build/linux_amd64
	GOOS=linux GOARCH=amd64 go build -o build/linux_amd64/mgit .

arm64: $(SRCS)
	mkdir -p build/linux_arm64
	GOOS=linux GOARCH=arm64 go build -o build/linux_arm64/mgit .

.PHONY: clean
clean:
	rm -r build
