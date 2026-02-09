
VER = 1.1.0 # 手动修改，指定当前版本号
PLATFORM = $(shell uname -s)
BRANCH = $(shell git branch --show-current)

CC := go build -v -ldflags="-w -X 'iploc/ver.BuildVersion=$(VER)' \
 -X 'iploc/ver.BuildDate=$(shell date +"%Y-%m-%dT%H:%M:%S")' \
 -X 'iploc/ver.BuildGoVersion=$(shell go version)' \
 -X 'iploc/ver.BuildPlatform=$(PLATFORM)' \
 -X 'iploc/ver.BuildBranch=$(BRANCH)' \
 -X 'iploc/ver.BuildCommitHash=$(shell git rev-parse HEAD)'"

.PHONY: iplocd clean

iplocd: 
	$(CC) -o iplocd ./cmd/iploc

clean:
	rm -f iplocd
