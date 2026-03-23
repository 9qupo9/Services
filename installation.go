package main

func getInstallationData() []PageData {
	manualInstallBlock := PageData{
		MainTitle: "Manual Installation",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", "", "Official Documentation"},
					{"", "", "", "Recommended Hardware: 6 Cores, 16GB RAM, 400GB of storage (NVME), 100 Mb/s"},
					{"", "", `# install dependencies, if needed
sudo apt update && sudo apt upgrade -y
sudo apt install curl git wget htop tmux build-essential jq make lz4 gcc unzip -y`, ""},
				},
			},
		},
	}

	fullInstallBlock := PageData{
		MainTitle: "Full Installation Script",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", `# install go, if needed
cd $HOME
VER="1.22.5"
wget "https://golang.org/dl/go$VER.linux-amd64.tar.gz"
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf "go$VER.linux-amd64.tar.gz"
rm "go$VER.linux-amd64.tar.gz"
[ ! -f ~/.bash_profile ] && touch ~/.bash_profile
echo "export PATH=$PATH:/usr/local/go/bin:~/go/bin" >> ~/.bash_profile
source $HOME/.bash_profile
[ ! -d ~/go/bin ] && mkdir -p ~/go/bin

# set vars
echo "export MONIKER="test"" >> $HOME/.bash_profile
echo "export STORY_CHAIN_ID="aeneid"" >> $HOME/.bash_profile
echo "export STORY_PORT="52"" >> $HOME/.bash_profile
source $HOME/.bash_profile

# download binaries
cd $HOME
rm -rf story-geth
git clone https://github.com/piplabs/story-geth.git
cd story-geth
git checkout v1.2.0
make geth
mv build/bin/geth  $HOME/go/bin/
[ ! -d "$HOME/.story/story" ] && mkdir -p "$HOME/.story/story"
[ ! -d "$HOME/.story/geth" ] && mkdir -p "$HOME/.story/geth"

# install Story
cd $HOME
rm -rf story
git clone https://github.com/piplabs/story
cd story
git checkout v1.5.2
go build -o story ./client

mkdir -p $HOME/go/bin/
mv $HOME/story/story $HOME/go/bin/

# init story app
story init --moniker $MONIKER --network $STORY_CHAIN_ID

# set seeds and peers
SEEDS="46b7995b0b77515380000b7601e6fc21f783e16f@story-testnet-seed.itrocket.net:52656"
PEERS="01f8a2148a94f0267af919d2eab78452c90d9864@story-testnet-peer.itrocket.net:52656,580be4f3e5f505ed0ea15510997aeeb74e35408e@35.211.167.181:26656,b965eed902107d29df3669b2ff9a93859db236a3@49.12.92.82:56356,b540a4a88399bee252207ab9cf783c14fcefd4dc@65.108.30.59:26656,eaafb2e2f65c772663e7b274b1d9f3a2d809bfe7@35.211.186.137:26656,5812d193191d98dbd732f6266192aa401c839a16@65.21.88.99:14656,0eda723784a874798b173df8f17545f9984b86e6@35.211.230.141:26656,7c393d84954d623878dcf4bf400154d567f68636@35.211.167.218:26656,1db54c7d607e1445800ef3028a74acbff7dba00b@57.128.184.4:26656,84f26098dc3736c501de372c85bb8794a1bd50e5@65.109.69.188:26656,95f9f5c703cfad2960841066abbdc17bb579a3f9@141.94.138.48:26661"
sed -i -e "/^\[p2p\]/,/^\[/{s/^[[:space:]]*seeds *=.*/seeds = \"$SEEDS\"/}" \
       -e "/^\[p2p\]/,/^\[/{s/^[[:space:]]*persistent_peers *=.*/persistent_peers = \"$PEERS\"/}" $HOME/.story/story/config/config.toml

# set custom ports in story.toml file
sed -i.bak -e "s%:1317%:${STORY_PORT}317%g; s%:8551%:${STORY_PORT}551%g" $HOME/.story/story/config/story.toml

# set custom ports in config.toml file
sed -i.bak -e "s%:26658%:${STORY_PORT}658%g; s%:26657%:${STORY_PORT}657%g; s%:26656%:${STORY_PORT}656%g; s%^external_address = \"\"%external_address = \"$(wget -qO- eth0.me):${STORY_PORT}656\"%; s%:26660%:${STORY_PORT}660%g" $HOME/.story/story/config/config.toml

# enable prometheus and disable indexing
sed -i -e "s/prometheus = false/prometheus = true/" $HOME/.story/story/config/config.toml
sed -i -e "s/^indexer *=.*/indexer = \"null\"/" $HOME/.story/story/config/config.toml

# create geth servie file
sudo tee /etc/systemd/system/story-geth.service > /dev/null <<EOF
[Unit]
Description=Story Geth daemon
After=network-online.target

[Service]
User=$USER
ExecStart=$HOME/go/bin/geth --aeneid --syncmode full --http --http.api eth,net,web3,engine --http.vhosts '*' --http.addr 0.0.0.0 --http.port ${STORY_PORT}545 --authrpc.port ${STORY_PORT}551 --ws --ws.api eth,web3,net,txpool --ws.addr 0.0.0.0 --ws.port ${STORY_PORT}546
Restart=on-failure
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

# create story service file
sudo tee /etc/systemd/system/story.service > /dev/null <<EOF
[Unit]
Description=Story Service
After=network.target

[Service]
User=$USER
WorkingDirectory=$HOME/.story/story
ExecStart=$(which story) run

Restart=on-failure
RestartSec=5
LimitNOFILE=65535
[Install]
WantedBy=multi-user.target
EOF

# download snapshots
# backup priv_validator_state.json
cp $HOME/.story/story/data/priv_validator_state.json $HOME/.story/story/priv_validator_state.json.backup

# remove old data and unpack Story snapshot
rm -rf $HOME/.story/story/data
curl https://server-3.itrocket.net/testnet/story/story_2026-01-30_13864394_snap.tar.lz4 | lz4 -dc - | tar -xf - -C $HOME/.story/story

# restore priv_validator_state.json
mv $HOME/.story/story/priv_validator_state.json.backup $HOME/.story/story/data/priv_validator_state.json

# delete geth data and unpack Geth snapshot
rm -rf $HOME/.story/geth/aeneid/geth/chaindata
mkdir -p $HOME/.story/geth/aeneid/geth
curl https://server-3.itrocket.net/testnet/story/geth_story_2026-01-30_13864394_snap.tar.lz4 | lz4 -dc - | tar -xf - -C $HOME/.story/geth/aeneid/geth

# enable and start geth, story
sudo systemctl daemon-reload
sudo systemctl enable story story-geth
sudo systemctl restart story-geth && sleep 5 && sudo systemctl restart story

# check logs`, ""},
				},
			},
		},
	}

	automaticInstallBlock := PageData{
		MainTitle: "Automatic Installation",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", `source <(curl -s https://itrocket.net/api/testnet/story/story-autoinstall/)`, ""},
				},
			},
		},
	}

	cosmovisorSetupBlock := PageData{
		MainTitle: "Cosmovisor Setup",
		Sections: []APISection{
			{
				Title: "Install go, if needed:",
				Endpoints: []APIEndpoint{
					{"", "", `cd $HOME
VER="1.22.5"
wget "https://golang.org/dl/go$VER.linux-amd64.tar.gz"
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf "go$VER.linux-amd64.tar.gz"
rm "go$VER.linux-amd64.tar.gz"
[ ! -f ~/.bash_profile ] && touch ~/.bash_profile
echo "export PATH=$PATH:/usr/local/go/bin:~/go/bin" >> ~/.bash_profile
source $HOME/.bash_profile
[ ! -d ~/go/bin ] && mkdir -p ~/go/bin`, ""},
				},
			},
			{
				Title: "Install and init Cosmovisor:",
				Endpoints: []APIEndpoint{
					{"", "", `go install cosmossdk.io/tools/cosmovisor/cmd/cosmovisor@latest
echo "export DAEMON_NAME="story"" >> $HOME/.bash_profile
echo "export DAEMON_HOME="$HOME/.story/story"" >> $HOME/.bash_profile
source $HOME/.bash_profile
cosmovisor init $(which story)`, ""},
				},
			},
			{
				Title: "Create a directory and download the current version of story:",
				Endpoints: []APIEndpoint{
					{"", "", `mkdir -p $HOME/.story/story/cosmovisor/upgrades/v1.5.2/bin
wget -O $HOME/.story/story/cosmovisor/upgrades/v1.5.2/bin/story https://github.com/piplabs/story/releases/download/v1.5.2/story-linux-amd64
chmod +x $HOME/.story/story/cosmovisor/upgrades/v1.5.2/bin/story`, ""},
				},
			},
			{
				Title: "Update service file:",
				Endpoints: []APIEndpoint{
					{"", "", `sudo tee /etc/systemd/system/story.service > /dev/null << EOF
[Unit]
Description=story node service
After=network-online.target

[Service]
User=$USER
Environment="DAEMON_NAME=story"
Environment="DAEMON_HOME=$HOME/.story/story"
Environment="DAEMON_RESTART_AFTER_UPGRADE=true"
Environment="UNSAFE_SKIP_BACKUP=true"
Environment="DAEMON_DATA_BACKUP_DIR=$HOME/.story/story/data"
ExecStart=$(which cosmovisor) run run
Restart=on-failure
RestartSec=10
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF`, ""},
				},
			},
			{
				Title: "Enable and start Story using Cosmovisor:",
				Endpoints: []APIEndpoint{
					{"", "", `sudo systemctl daemon-reload
sudo systemctl enable story
sudo systemctl restart story && sudo journalctl -u story -f`, ""},
				},
			},
		},
	}

	createValidatorBlock := PageData{
		MainTitle: "Create validator",
		Sections: []APISection{
			{
				Title: "View your validator key",
				Endpoints: []APIEndpoint{
					{"", "", `story validator export`, ""},
				},
			},
			{
				Title: "Export EVM private key",
				Endpoints: []APIEndpoint{
					{"", "", `story validator export --export-evm-key`, ""},
				},
			},
			{
				Title: "View EVM private key and make a key backup",
				Endpoints: []APIEndpoint{
					{"", "", `cat $HOME/.story/story/config/private_key.txt`, ""},
				},
			},
			{
				Title: "Before creating a validator, wait for your node to get fully synced. Once \"catching_up\" is \"false\", move on to the next step",
				Endpoints: []APIEndpoint{
					{"", "", `curl localhost:$(sed -n '/\[rpc\]/,/laddr/ { /laddr/ {s/.*://; s/".*//; p} }' $HOME/.story/story/config/config.toml)/status | jq`, ""},
				},
			},
			{
				Title: "Create validator, locked",
				Endpoints: []APIEndpoint{
					{"", "", `story validator create --stake 1024000000000000000000 --moniker $MONIKER --chain-id 1315 --unlocked=false`, ""},
				},
			},
			{
				Title: "Create validator, unlocked",
				Endpoints: []APIEndpoint{
					{"", "", `story validator create --stake 1024000000000000000000 --moniker $MONIKER --chain-id 1315 --unlocked=true`, ""},
				},
			},
			{
				Title: "Remember to backup your validator priv_key from here:",
				Endpoints: []APIEndpoint{
					{"", "", `cat $HOME/.story/story/config/priv_validator_key.json`, ""},
				},
			},
		},
	}

	firewallRulesBlock := PageData{
		MainTitle: "Firewall rules",
		Sections: []APISection{
			{
				Title: "Configure firewall rules:",
				Endpoints: []APIEndpoint{
					{"", "", `sudo ufw allow 30303/tcp comment geth_p2p_port
sudo ufw allow 26656/tcp comment story_p2p_port`, ""},
				},
			},
		},
	}

	deleteNodeBlock := PageData{
		MainTitle: "Delete node",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", `sudo systemctl stop story story-geth
sudo systemctl disable story story-geth
rm -rf $HOME/.story
sudo rm /etc/systemd/system/story.service /etc/systemd/system/story-geth.service
sudo systemctl daemon-reload`, ""},
				},
			},
		},
	}

	return []PageData{manualInstallBlock, fullInstallBlock, automaticInstallBlock, cosmovisorSetupBlock, createValidatorBlock, firewallRulesBlock, deleteNodeBlock}
}