package main


func main() {
	// init conf struct, fill with data, 
	ptrCmdConf := &config {
		commands: getCommands(),
	}

	startRepl(ptrCmdConf)

}
