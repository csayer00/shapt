// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026 C. Sayer

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"shapt/src/libshapt"
)

func ni() {
	fmt.Println("\033[1;97m\033[94m->\033[0m This command or feature is not implemented yet in this version.")
}

func inst(pkg string) []int {
	c := exec.Command("apt", "install", "-y", pkg)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	if e := c.Run(); e != nil {
		//Todo: get error recognizer
		log.Printf("\033[1;97m\033[94m->\033[0m Installation failed with %v\n", e)
		return []int{1}
	}
	return []int{0}
}

func uinst(pkg string) []int {
	c := exec.Command("apt", "remove", "-y", pkg)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	if e := c.Run(); e != nil {
		//Todo: get error recognizer
		log.Printf("\033[1;97m\033[94m->\033[0m Removal failed with %v\n", e)
		return []int{1}
	}
	return []int{0}
}

func upd() {
	c := exec.Command("apt", "update", "-y")
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if e := c.Run(); e != nil {
		//Todo: get error recognizer
		log.Printf("\033[1;97m\033[94m->\033[0m Update failed with %v\n", e)
	}
	fmt.Printf("\033[1;97m\033[94m->\033[0m Updated repos\n")
}

func main() {
	//Codename plans
	// 0.1 silver
	// 0.2 phoenix
	// 0.3 beaver
	// 0.4 otter
	// 0.5 mountain
	// 0.6 dew
	// 0.7 bulldozer

	//Check if user is root
	if os.Geteuid() != 0 {
		fmt.Println("\033[1;97m\033[94m->\033[0m Fatal: user is not root. Did you run as root?")
		os.Exit(1)
	}
	db1 := libshapt.Initialize("shapt")
	for {
		ans1 := libshapt.Runsh(db1)
		if ans1[0] == "install" && ans1[1] != "" {
			fmt.Printf("\033[1;97m\033[33m==>\033[0m Install package %s from apt\n", ans1[1])
			st := inst(ans1[1])
			if st[0] == 0 {
				fmt.Printf("\033[1;97m\033[94m->\033[0m Installed package %s from apt\n", ans1[1])
			}
		} else if ans1[0] == "install" && ans1[1] == "" || ans1[1] == " " {
			fmt.Printf("\033[1;91m!! Please specify a package to install. ans1 0: %s ans1 1: %s !!\033[0m\n", ans1[0], ans1[1])

		} else if ans1[0] == "update" {
			fmt.Println("\033[1;97m\033[33m==>\033[0m Update apt package repos")
			upd()

		} else if ans1[0] == "lu" {
			fmt.Println("\033[1;97m\033[33m==>\033[0m List upgradable packages")
			c := exec.Command("apt", "list", "--upgradable")
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			if e := c.Run(); e != nil {
				log.Printf("\033[1;97m\033[94m->\033[0m Command failed. \n> %v", e)
			}

		} else if ans1[0] == "ui" && ans1[1] != "" {
			fmt.Printf("\033[1;97m\033[33m==>\033[0m Update repos and install package %s from apt\n", ans1[1])
			upd()
			st := inst(ans1[1])
			if st[0] == 0 {
				fmt.Printf("\033[1;97m\033[94m->\033[0m Installed package %s from apt\n", ans1[1])
			}

		} else if ans1[0] == "ui" && ans1[1] == "" || ans1[1] == " " {
			fmt.Printf("\033[1;91m!! Please specify a package to install. ans1 0: %s ans1 1: %s !!\033[0m\n", ans1[0], ans1[1])

		} else if ans1[0] == "upgrade" {
			fmt.Println("\033[1;97m\033[33m==>\033[0m Upgrade system")
			c := exec.Command("apt", "upgrade", "-y")
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			if e := c.Run(); e != nil {
				log.Printf("\033[1;97m\033[94m->\033[0m Upgrade failed\n> %v", e)
			}

		} else if ans1[0] == "fsdu" {
			fmt.Println("\033[1;97m\033[33m==>\033[0m Upgrade system + flatpak and snap packages")
			ni()

		} else if ans1[0] == "fsdi" {
			fmt.Println("\033[1;97m\033[33m==>\033[0m Check if packages are availible from flatpak, snap, or deb(apt)")
			ni()

		} else if ans1[0] == "uni" && ans1[1] != "" {
			fmt.Printf("\033[1;97m\033[33m==>\033[0m Unnstall package %s\n", ans1[1])
			st := uinst(ans1[1])
			if st[0] == 0 {
				fmt.Printf("\033[1;97m\033[94m->\033[0m Uninstalled package %s from apt\n", ans1[1])
			}

		} else if ans1[0] == "uni" && ans1[1] == "" || ans1[1] == " " {
			fmt.Printf("\033[1;91m!! Please specify a package to uninstall. ans1 0: %s ans1 1: %s !!\033[0m\n", ans1[0], ans1[1])

		} else if ans1[0] == "atr" {
			fmt.Println("\033[1;97m\033[33m==>\033[0m Autoremove packages")
			c := exec.Command("apt", "autoremove")
			c.Stdin = os.Stdin
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			if e := c.Run(); e != nil {
				log.Printf("\033[1;97m\033[94m->\033[0m Autoremoval failed\n> %v", e)
			}

		} else if ans1[0] == "exit" || ans1[0] == "quit" {
			fmt.Println("\033[1;97m\033[33m==>\033[0m Exit shapt")
			os.Exit(0)

		} else if ans1[0] == "credits" || ans1[0] == "crd" || ans1[0] == "cred" || ans1[0] == "who" {
			fmt.Println("[ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ]")
			fmt.Println("[ ]                                                [ ]")
			fmt.Println("[ ]  shapt pre-release 0.1 (silver) by C. Sayer    [ ]")
			fmt.Println("[ ]  Licensed under the 3 clause BSD license       [ ]")
			fmt.Println("[ ]                                                [ ]")
			fmt.Println("[ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ][ ]")

		} else if ans1[0] == "help" || ans1[0] == "?" {
			fmt.Println("\033[1;97m\033[33m==>\033[0m Commands:")
			fmt.Println("\033[1;97m\033[94m->\033[0m install: Installs one app. Later revs of shapt will have support for multiple")
			fmt.Println("\033[1;97m\033[94m->\033[0m ui: Update repos and install an app")
			fmt.Println("\033[1;97m\033[94m->\033[0m fsdi: Check if the app exists in flatpak, snap, and deb and ask user for which to install")
			fmt.Println("\033[1;97m\033[94m->\033[0m update: Update apt repos")
			fmt.Println("\033[1;97m\033[94m->\033[0m upgrade: Upgrade system with apt")
			fmt.Println("\033[1;97m\033[94m->\033[0m lu: List upgradable packages")
			fmt.Println("\033[1;97m\033[94m->\033[0m fsdu: Upgrade flatpak, snap, and deb packages")
			fmt.Println("\033[1;97m\033[94m->\033[0m uni: Uninstall")
			fmt.Println("\033[1;97m\033[94m->\033[0m atr: Autoremove")
		} else {
			fmt.Printf("\033[1;91m!! Command not recognized or not implemented yet. ans1 0: %s ans1 1: %s !!\033[0m\n", ans1[0], ans1[1])
		}
	}
}
