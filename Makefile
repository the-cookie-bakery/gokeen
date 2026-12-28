.PHONY: generate generate-keen generate-gun generate-font generate-keycards generate-martians generate-vorticons generate-signs generate-spaceship generate-keen1 generate-keen1-blocks generate-keen1-specials generate-keen1-levels generate-hazards generate-items test toolchain-test vet build run run-editor check ci assetcheck assetlint levelcheck packcheck lint

REPO_ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
SOURCE_DIR := $(REPO_ROOT)/source
TOOLCHAIN_DIR := $(REPO_ROOT)/toolchain
RAW_ASSETS := $(REPO_ROOT)/assets
BUILD_DIR := $(REPO_ROOT)/build
TOOLS_DIR := $(REPO_ROOT)/tools
PYTHON ?= python3
GENERATE = $(PYTHON) $(TOOLS_DIR)/generate.py

generate:
	go generate -C $(SOURCE_DIR) ./assets ./shaders

generate-font:
	$(GENERATE) common font

generate-signs:
	$(GENERATE) common props signs

generate-spaceship:
	$(GENERATE) common props spaceship

generate-keen1:
	$(GENERATE) keen1 blocks --all
	$(GENERATE) keen1 specials --all

generate-keen1-blocks:
	$(GENERATE) keen1 blocks --all

generate-keen1-specials:
	$(GENERATE) keen1 specials --all

generate-keen1-levels:
	$(GENERATE) keen1 levels --campaign

generate-hazards:
	$(GENERATE) keen1 blocks fire pat_pat water

generate-items:
	$(GENERATE) common items --all

generate-keen:
	$(GENERATE) common characters --all

generate-gun:
	$(GENERATE) common items gun

generate-keycards:
	$(GENERATE) common items keycards
	$(GENERATE) common doors keycards

generate-martians:
	$(GENERATE) common enemies martians

generate-vorticons:
	$(GENERATE) common enemies vorticons

test:
	go test -C $(SOURCE_DIR) ./...
	go test -C $(TOOLCHAIN_DIR) ./...

toolchain-test:
	go test -C $(TOOLCHAIN_DIR) ./...

vet:
	go vet -C $(SOURCE_DIR) ./...

build:
	mkdir -p $(BUILD_DIR)
	go build -C $(SOURCE_DIR) -o $(BUILD_DIR)/gokeen ./cmds/gokeen
	go build -C $(SOURCE_DIR) -o $(BUILD_DIR)/gokeen-editor ./cmds/gokeen-editor
	go build -C $(SOURCE_DIR) -o $(BUILD_DIR)/gokeen-showcase ./cmds/gokeen-showcase
	go build -C $(TOOLCHAIN_DIR) -o $(BUILD_DIR)/gokeen-assetconv ./assetconv
	go build -C $(TOOLCHAIN_DIR) -o $(BUILD_DIR)/gokeen-assetimport ./assetimport
	go build -C $(TOOLCHAIN_DIR) -o $(BUILD_DIR)/gokeen-assetcheck ./assetcheck
	go build -C $(TOOLCHAIN_DIR) -o $(BUILD_DIR)/gokeen-levelcheck ./levelcheck

run:
	go run -C $(SOURCE_DIR) ./cmds/gokeen

run-editor:
	go run -C $(SOURCE_DIR) ./cmds/gokeen-editor

assetcheck:
	go run -C $(TOOLCHAIN_DIR) ./assetcheck -pack $(SOURCE_DIR)/assets/pack/gokeen.gkp -levels $(SOURCE_DIR)/levels/data -sources $(SOURCE_DIR)/assets

assetlint:
	$(PYTHON) $(TOOLS_DIR)/inspect/assetlint.py

levelcheck:
	go run -C $(TOOLCHAIN_DIR) ./levelcheck -pack $(SOURCE_DIR)/assets/pack/gokeen.gkp -levels $(SOURCE_DIR)/levels/data

packcheck:
	$(PYTHON) $(TOOLS_DIR)/inspect/check_pack.py

lint:
	cd $(SOURCE_DIR) && gorify .
	cd $(TOOLCHAIN_DIR) && gorify .

check: generate test vet build assetlint assetcheck levelcheck packcheck lint

ci: check
