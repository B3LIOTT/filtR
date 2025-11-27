#!/bin/zsh

go mod tidy || {
  echo "Failed to tidy Go modules"
  exit 1
}

cd cmd

go build -o filtR main.go || {
  echo "Failed to build filtR"
  exit 1
}

chmod +x filtR

sudo mv filtR /usr/local/bin/filtR || {
  echo "Failed to move filtR to /usr/local/bin"
  exit 1
}

echo "filtR has been installed to /usr/local/bin/filtR"
