package main

func getCheatSheetData() []PageData {
	commandsBlock := PageData{
		MainTitle: "Useful Commands",
		Sections: []APISection{
			{
				Title: "Service Management:",
				Endpoints: []APIEndpoint{
					{"Check story logs:", "", "sudo journalctl -u story -f", ""},
					{"Check geth logs:", "", "sudo journalctl -u story-geth -f", ""},
					{"Restart story:", "", "sudo systemctl restart story", ""},
					{"Restart geth:", "", "sudo systemctl restart story-geth", ""},
					{"Stop story:", "", "sudo systemctl stop story", ""},
					{"Stop geth:", "", "sudo systemctl stop story-geth", ""},
				},
			},
			{
				Title: "Node Information:",
				Endpoints: []APIEndpoint{
					{"Check sync status:", "", "curl -s localhost:26657/status | jq .result.sync_info", ""},
					{"Get node ID:", "", "story tendermint show-node-id", ""},
					{"Check validator info:", "", "story validator show", ""},
					{"Get peer info:", "", "curl -s localhost:26657/net_info | jq .result.peers", ""},
				},
			},
		},
	}

	walletBlock := PageData{
		MainTitle: "Wallet Commands",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"Create wallet:", "", "story wallet create", ""},
					{"Import wallet:", "", "story wallet import", ""},
					{"List wallets:", "", "story wallet list", ""},
					{"Export wallet:", "", "story wallet export", ""},
					{"Check balance:", "", "story wallet balance", ""},
				},
			},
		},
	}

	return []PageData{commandsBlock, walletBlock}
}