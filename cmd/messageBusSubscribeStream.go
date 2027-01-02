/*
Copyright © 2023 IceWhaleTech

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/net/websocket"
)

// messageBusSubscribeStreamCmd represents the messageBusSubscribeStream command
var messageBusSubscribeStreamCmd = &cobra.Command{
	Use:   "stream",
	Short: "subscribe to all events and actions in message bus",
	Run: func(cmd *cobra.Command, args []string) {
		rootURL, err := rootCmd.PersistentFlags().GetString(FlagRootURL)
		if err != nil {
			log.Fatalln(err.Error())
		}

		if err := printStream(rootURL, cmd.OutOrStdout()); err != nil {
			log.Fatalln(err.Error())
		}
	},
}

func init() {
	messageBusSubscribeCmd.AddCommand(messageBusSubscribeStreamCmd)
}

// printStream prints every message until the connection ends.
func printStream(rootURL string, out io.Writer) error {
	wsURL := fmt.Sprintf("ws://%s/%s/stream", strings.TrimRight(rootURL, "/"), BasePathMessageBus)

	ws, err := websocket.Dial(wsURL, "", "http://localhost")
	if err != nil {
		return err
	}
	defer ws.Close()

	log.Printf("subscribed to %s via websocket", wsURL)

	for {
		var message []byte
		if err := websocket.Message.Receive(ws, &message); err != nil {
			return err
		}

		var output bytes.Buffer
		if err := json.Indent(&output, message, "", "  "); err != nil {
			log.Println(err.Error())
			continue
		}
		fmt.Fprintln(out, output.String())
	}
}
