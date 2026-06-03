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

go build -o filtR-cli filtr-cli/main.go || {
  echo "Failed to build filtR-cli"
  exit 1
}

chmod +x filtR
chmod +x filtR-cli

sudo mv filtR /usr/local/bin/filtR || {
  echo "Failed to move filtR to /usr/local/bin"
  exit 1
}

sudo mv filtR-cli /usr/local/bin/filtR-cli || {
  echo "Failed to move filtR-cli to /usr/local/bin"
  exit 1
}

echo "filtR has been installed to /usr/local/bin/filtR"
echo "filtR-cli has been installed to /usr/local/bin/filtR-cli"
