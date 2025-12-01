package cli

import (
	"fmt"
	"strings"
)

// ASCII banner for go-backup
const banner = `
                              ░██                              ░██                             
                              ░██                              ░██                             
 ░████████  ░███████          ░████████   ░██████    ░███████  ░██    ░██░██    ░██ ░████████  
░██    ░██ ░██    ░██ ░██████ ░██    ░██       ░██  ░██    ░██ ░██   ░██ ░██    ░██ ░██    ░██ 
░██    ░██ ░██    ░██         ░██    ░██  ░███████  ░██        ░███████  ░██    ░██ ░██    ░██ 
░██   ░███ ░██    ░██         ░███   ░██ ░██   ░██  ░██    ░██ ░██   ░██ ░██   ░███ ░███   ░██ 
 ░█████░██  ░███████          ░██░█████   ░█████░██  ░███████  ░██    ░██ ░█████░██ ░██░█████  
       ░██                                                                          ░██        
 ░███████                                                                           ░██        
                                                                                               
`

const (
	ColorReset  = "\033[0m"
	ColorCyan   = "\033[36m"
	ColorRed    = "\033[31m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorGreen  = "\033[32m"
)

func PrintBanner() {
	colors := []string{ColorRed, ColorYellow, ColorBlue, ColorGreen}
	lines := strings.Split(banner, "\n")
	for i, line := range lines {
		color := colors[i%len(colors)]
		fmt.Println(color + line + ColorReset)
	}
	fmt.Println("go-backup CLI - Google Drive backup utility")
	fmt.Println("Author  : Gabriel Jones")
	fmt.Println("Version : 1.0")
	fmt.Println()
}
