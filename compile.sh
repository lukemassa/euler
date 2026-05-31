#!/bin/bash


go list -export -deps -f 'packagefile {{.ImportPath}}={{.Export}}' | grep -v '^packagefile unsafe=' > import.cfg
go tool compile -importcfg import.cfg main.go
