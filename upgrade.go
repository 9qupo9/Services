package main

func getUpgradeData() []PageData {
	manualUpgradeBlock := PageData{
		MainTitle: "Manual upgrade",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", `cd $HOME
rm -rf story
git clone https://github.com/piplabs/story
cd story
git checkout v1.5.2
go build -o story ./client

#sudo systemctl stop story-geth
#wget -O $(which geth) https://github.com/piplabs/story-geth/releases/download/v1.1.0/geth-linux-amd64
#chmod +x $(which geth)
#sudo systemctl start story-geth
sudo mv $HOME/story/story $(which story)
sudo systemctl restart story && sudo journalctl -u story -f`, ""},
				},
			},
		},
	}

	automaticUpgradeBlock := PageData{
		MainTitle: "Automatic upgrade (Cosmovisor)",
		Sections: []APISection{
			{
				Title: "Update story-geth:",
				Endpoints: []APIEndpoint{
					{"", "", `cd $HOME
sudo systemctl stop story-geth
wget -O $(which geth) https://github.com/piplabs/story-geth/releases/download/v1.3.0/geth-linux-amd64
chmod +x $(which geth)
sudo systemctl start story-geth`, ""},
				},
			},
			{
				Title: "Create upgrade folders:",
				Endpoints: []APIEndpoint{
					{"", "", `cd $HOME
mkdir -p $HOME/.story/story/cosmovisor/upgrades/v1.5.2/bin
wget -O $HOME/.story/story/cosmovisor/upgrades/v1.5.2/bin/story https://github.com/piplabs/story/releases/download/v1.5.2/story-linux-amd64
chmod +x $HOME/.story/story/cosmovisor/upgrades/v1.5.2/bin/story`, ""},
				},
			},
			{
				Title: "Create upgrade simlink:",
				Endpoints: []APIEndpoint{
					{"", "", `echo '{"name":"v1.5.2","time":"0001-01-01T00:00:00Z","height":2065886}' > $HOME/.story/story/cosmovisor/upgrades/v1.5.2/upgrade-info.json`, ""},
				},
			},
			{
				Title: "Check current simlink:",
				Endpoints: []APIEndpoint{
					{"", "", `ls -l $HOME/.story/story/cosmovisor/current`, ""},
				},
			},
			{
				Title: "Check upgrade info:",
				Endpoints: []APIEndpoint{
					{"", "", `cat $HOME/.story/story/cosmovisor/upgrades/v1.5.2/upgrade-info.json`, ""},
				},
			},
			{
				Title: "Sets up an automatic upgrade in Cosmovisor:",
				Endpoints: []APIEndpoint{
					{"", "", `cosmovisor add-upgrade v1.5.2 $HOME/.story/story/cosmovisor/upgrades/v1.5.2/bin/story --force --upgrade-height 10886688`, ""},
				},
			},
			{
				Title: "Check upgrade info:",
				Endpoints: []APIEndpoint{
					{"", "", `cosmovisor show-upgrade-info`, ""},
				},
			},
		},
	}

	automaticSystemdUpgradeBlock := PageData{
		MainTitle: "Automatic upgrade (Systemd)",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", `cd $HOME && \
rm -rf story && \
git clone https://github.com/piplabs/story && \
cd story && \
git checkout v1.5.2 && \
go build -o story ./client  && \
#sudo systemctl stop story-geth && \
#wget -O $(which geth) https://github.com/piplabs/story-geth/releases/download/v1.1.0/geth-linux-amd64 && \
#chmod +x $(which geth) && \
#sudo systemctl start story-geth && \
old_bin_path=$(which story) && \
home_path=$HOME && \
rpc_port=$(grep -m 1 -oP '^laddr = "\K[^"]+' "$HOME/.story/story/config/config.toml" | cut -d ':' -f 3) && \
[[ -z "$rpc_port" ]] && rpc_port=$(grep -oP 'node = "tcp://[^:]+:\K\d+' "$HOME/.story/story/config/client.toml") ; \
tmux new -s story-upgrade "sudo bash -c 'curl -s https://raw.githubusercontent.com/itrocket-team/testnet_guides/main/utils/autoupgrade/upgrade.sh | bash -s -- -u \"10886688\" -b story -n \"$HOME/story/story\" -o \"$old_bin_path\" -h \"$home_path\" -p \"undefined\" -r \"$rpc_port\"'"`, ""},
				},
			},
		},
	}

	return []PageData{manualUpgradeBlock, automaticUpgradeBlock, automaticSystemdUpgradeBlock}
}