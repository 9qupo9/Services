package main

func getApiSyncData() []PageData {
	rpcBlock := PageData{
		MainTitle: "RPC, API, gRPC",
		Sections: []APISection{
			{
				Title: "Cosmos:",
				Endpoints: []APIEndpoint{
					{"RPC:", "https://story-testnet-rpc.itrocket.net", "", ""},
					{"Websocket:", "wss://story-testnet-rpc.itrocket.net/websocket", "", ""},
					{"API:", "https://story-testnet-api.itrocket.net", "", ""},
					{"Custom REST API (20 req/s max):", "https://api-story-testnet.itrocket.net", "", ""},
				},
			},
			{
				Title: "Ethereum Virtual Machine (EVM):",
				Endpoints: []APIEndpoint{
					{"JSON-RPC:", "https://story-testnet-evm.itrocket.net:443", "", ""},
					{"Websocket:", "wss://story-testnet-wss.itrocket.net:443", "", ""},
				},
			},
		},
	}

	peersBlock := PageData{
		MainTitle: "Peers, Seeds, Live Peers, Addrbook",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"peers:", "", "01f8a2148a94f0267af919d2eab78452c90d9864@story-testnet-peer.itrocket.net:52656", ""},
					{"seeds:", "", "46b7995b0b77515380000b7601e6fc21f783e16f@story-testnet-seed.itrocket.net:52656", ""},
					{"live peers: (10 active)", "", `PEERS="01f8a2148a94f0267af919d2eab78452c90d9864@story-testnet-peer.itrocket.net:52656,580be4f3e5f505ed0ea15510997aeeb74e35408e@35.211.167.181:26656,b965eed902107d29df3669b2ff9a93859db236a3@49.12.92.82:56356,b540a4a88399bee252207ab9cf783c14fcefd4dc@65.108.30.59:26656,eaafb2e2f65c772663e7b274b1d9f3a2d809bfe7@35.211.186.137:26656,5812d193191d98dbd732f6266192aa401c839a16@65.21.88.99:14656,0eda723784a874798b173df8f17545f9984b86e6@35.211.230.141:26656,7c393d84954d623878dcf4bf400154d567f68636@35.211.167.218:26656,1db54c7d607e1445800ef3028a74acbff7dba00b@57.128.184.4:26656,84f26098dc3736c501de372c85bb8794a1bd50e5@65.109.69.188:26656" sed -i -e "/^\[p2p\]/,/^\[/{s/^[[:space:]]*persistent_peers *=.*/persistent_peers = \"$PEERS\"/}" $HOME/.story/story/config/config.toml`, ""},
					{"peers scanner:", "", "", "Stale peers can lead to node inefficiency over time. Below are 4 active peers found by our network scanner. These are verified for decent uptime in real time."},
					{"", "", `PEERS="2440358221774ba82360a08edd4bf5d43ed441a5@65.109.22.211:52656,01f8a2148a94f0267af919d2eab78452c90d9864@story-testnet-rpc.itrocket.net:52656,01f8a2148a94f0267af919d2eab78452c90d9864@65.108.202.51:52656,75bfd9c3b07b9d36374ee3a30658f6f554edfe77@65.109.120.211:37656" sed -i -e "/^\[p2p\]/,/^\[/{s/^[[:space:]]*persistent_peers *=.*/persistent_peers = \"$PEERS\"/}" $HOME/.story/story/config/config.toml`, ""},
					{"addrbook: (upd 1h)", "", `wget -O $HOME/.story/story/config/addrbook.json https://server-3.itrocket.net/testnet/story/addrbook.json`, ""},
					{"genesis:", "", `wget -O $HOME/.story/story/config/genesis.json https://server-3.itrocket.net/testnet/story/genesis.json`, ""},
					{"enode:", "", `geth --exec 'admin.addPeer("enode://e612cc32e85928b9311927f5682d0154fa41a22a7be8e2be68a4d1b2c64db363efbcae2dfa9b98ee3acb91341abf70d8683bcd80faf11f063ff0afb2a0655058@story-testnet-enode.itrocket.net:30301")' attach ~/.story/geth/aeneid/geth.ipc sudo systemctl restart story-geth && sudo journalctl -u story-geth -f`, ""},
				},
			},
		},
	}

	snapshotBlock := PageData{
		MainTitle: "Snapshot",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", `# install dependencies, and disable statesync to avoid sync issues
sudo apt install curl tmux jq lz4 unzip -y
sed -i.bak -E "s|^(enable[[:space:]]+=[[:space:]]+).*$|\1false|" $HOME/.story/story/config/config.toml

# stop node and backup priv_validator_state.json
sudo systemctl stop story story-geth
cp $HOME/.story/story/data/priv_validator_state.json $HOME/.story/story/priv_validator_state.json.backup

# remove old data and unpack Story snapshot
rm -rf $HOME/.story/story/data
curl https://server-3.itrocket.net/testnet/story/story_2026-01-30_13864394_snap.tar.lz4 | lz4 -dc - | tar -xf - -C $HOME/.story/story

# restore priv_validator_state.json
mv $HOME/.story/story/priv_validator_state.json.backup $HOME/.story/story/data/priv_validator_state.json

# delete geth data and unpack Geth snapshot
rm -rf $HOME/.story/geth/aeneid/geth/chaindata
curl https://server-3.itrocket.net/testnet/story/geth_story_2026-01-30_13864394_snap.tar.lz4 | lz4 -dc - | tar -xf - -C $HOME/.story/geth/aeneid/geth

# restart node and check logs
sudo systemctl restart story story-geth
sudo journalctl -u story-geth -u story -f`, ""},
				},
			},
		},
	}

	stateSyncBlock := PageData{
		MainTitle: "State Sync",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", `cd $HOME
sudo systemctl stop story story-geth

cp $HOME/.story/story/data/priv_validator_state.json $HOME/.story/story/priv_validator_state.json.backup
rm -rf $HOME/.story/story/data
mkdir $HOME/.story/story/data
mv $HOME/.story/story/priv_validator_state.json.backup $HOME/.story/story/data/priv_validator_state.json

peers="01f8a2148a94f0267af919d2eab78452c90d9864@story-testnet-peer.itrocket.net:52656,580be4f3e5f505ed0ea15510997aeeb74e35408e@35.211.167.181:26656,b965eed902107d29df3669b2ff9a93859db236a3@49.12.92.82:56356,b540a4a88399bee252207ab9cf783c14fcefd4dc@65.108.30.59:26656,eaafb2e2f65c772663e7b274b1d9f3a2d809bfe7@35.211.186.137:26656,5812d193191d98dbd732f6266192aa401c839a16@65.21.88.99:14656,0eda723784a874798b173df8f17545f9984b86e6@35.211.230.141:26656,7c393d84954d623878dcf4bf400154d567f68636@35.211.167.218:26656,1db54c7d607e1445800ef3028a74acbff7dba00b@57.128.184.4:26656,84f26098dc3736c501de372c85bb8794a1bd50e5@65.109.69.188:26656"

SNAP_RPC="https://story-testnet-rpc.itrocket.net:443"

sed -i.bak -e "s/^persistent_peers *=.*/persistent_peers = \"$peers\"/" $HOME/.story/story/config/config.toml

LATEST_HEIGHT=$(curl -s $SNAP_RPC/block | jq -r .result.block.header.height); BLOCK_HEIGHT=$((LATEST_HEIGHT - 1000)); TRUST_HASH=$(curl -s "$SNAP_RPC/block?height=$BLOCK_HEIGHT" | jq -r .result.block_id.hash)

echo $LATEST_HEIGHT $BLOCK_HEIGHT $TRUST_HASH && sleep 2

sed -i.bak -E "s|^(enable[[:space:]]+=[[:space:]]+).*$|\1true| ; s|^(rpc_servers[[:space:]]+=[[:space:]]+).*$|\1\"$SNAP_RPC,$SNAP_RPC\"| ; s|^(trust_height[[:space:]]+=[[:space:]]+).*$|\1$BLOCK_HEIGHT| ; s|^(trust_hash[[:space:]]+=[[:space:]]+).*$|\1\"$TRUST_HASH\"| ; s|^(seeds[[:space:]]+=[[:space:]]+).*$|\1\"\"|" $HOME/.story/story/config/config.toml

sudo systemctl restart story story-geth && sudo journalctl -u story -f`, ""},
				},
			},
		},
	}

	nodeSyncBlock := PageData{
		MainTitle: "Node Sync Status Checker",
		Sections: []APISection{
			{
				Title: "",
				Endpoints: []APIEndpoint{
					{"", "", `#!/bin/bash
rpc_port=$(grep -m 1 -oP '^laddr = "\K[^"]+' "$HOME/.story/story/config/config.toml" | cut -d ':' -f 3)
while true; do
  local_height=$(curl -s localhost:$rpc_port/status | jq -r '.result.sync_info.latest_block_height')
  network_height=$(curl -s https://story-testnet-rpc.itrocket.net/status | jq -r '.result.sync_info.latest_block_height')
  blocks_left=$((network_height - local_height))
  echo -e "\033[1;33mNode Height:\033[1;34m $local_height\033[0m \033[1;33m| Network Height:\033[1;36m $network_height\033[0m \033[1;33m| Blocks Left:\033[1;31m $blocks_left\033[0m"
  sleep 5
done`, ""},
				},
			},
		},
	}

	return []PageData{rpcBlock, peersBlock, snapshotBlock, stateSyncBlock, nodeSyncBlock}
}