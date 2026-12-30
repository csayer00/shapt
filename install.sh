#!/bin/bash
echo "==> shapt installer"
sleep 0.5
echo "---> Download public key and import to system"
curl -fsSL "https://raw.githubusercontent.com/csayer00/shapt-repo.github.io/refs/heads/main/pub.key" | sudo gpg --dearmor -o /usr/share/keyrings/shapt-archive-keyring.gpg
echo "---> Download public key and import to system done"
echo "---> Add shapt repository to list of APT repositories"
echo "deb [arch=amd64 signed-by=/usr/share/keyrings/shapt-archive-keyring.gpg] https://raw.githubusercontent.com/csayer00/shapt-repo.github.io/refs/heads/main stable main" | sudo tee /etc/apt/sources.list.d/shapt.list
echo "---> Ready to install shapt. Continuing in 1.5 seconds"
sudo apt update
echo "---> Synced shapt repo with system"
echo "---> Installing shapt"
sudo apt install shapt
echo "=> Done"
sudo shapt
