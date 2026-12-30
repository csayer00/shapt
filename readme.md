# shapt - manage package managers
shapt is a shell like app that makes managing multiple packages with multiple package managers easier.

> **Root access needed!** To use shapt, you need to have access to root so apt can run correctly. 

## Versions
Prerelease:
* 0.1 silver (latest)
* 0.2 phoenix (active development)
* 0.3 beaver
* 0.4 otter
* 0.5 mountain
* 0.6 dew
* 0.7 bulldozer
* 0.8 diamond
* 0.9 westie
* 1.0 breen

## Install
You will need to import my repo into your Ubuntu or Debian machine. Currently i only have Debian/ubuntu APT support.

Run in terminal:
`curl -fsSL https://raw.githubusercontent.com/csayer00/shapt/refs/heads/main/install.sh | sudo bash`

## Running
Make sure you are in the root folder of the release and run `sudo ./shapt`

## Building
Download the source code .zip and run makeall.sh. Make sure go is installed. The script will autorun shapt and also create a bin in ./bin/

## Commands
`install`: Install a package. Usage: `shapt> install btop` installs `btop` from `apt`. 

`update`: Updates the apt repos. Usage: `shapt> update` updates the `apt` repos

`upgrade`: Upgrades the system. Usage: `shapt> upgrade` upgrades the system

`atr`: Autoremove. Usage: `shapt> atr` runs `apt autoremove`.

`uni`: Uninstall a package. Usage: `shapt> uni btop` uninstalls `btop`

`lu`: List upgradable. Usage: `shapt> lu` lists packages that can be upgraded

`ui`: Update and install a package. Usage: `shapt> ui btop` updates `apt` repos and installs `btop`.

`fsdu`: Upgrade flatpak, snap, and deb packages. Usage: `shapt> fsdu`

`fsdi`: Installs a package from either flatpak, snap, or deb. If the package is found in multiple, user will be asked to install from which one. Usage: `fsdi android-studio` searches for android-studio in flatpak, snap, and deb and asks the user which package manager to install from

`help`: Shows commands

`quit` `exit`: Exits shapt

`credits` `crd` `cred` `who`: Shows credits

## Goals
### 1.0 goals
* Get 0.6 mountain out by Saturday
* Full support for flatpak and snap apps
* Bulk installing by 0.3 beaver
* Clean code
* Add features that are only on shapt

### 2.0 goals
* Background system daemon that auto checks for updates
* Make text consistent
* Make libshapt a good library for shell apps.
* Publish libshapt

