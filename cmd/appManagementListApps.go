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
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/IceWhaleTech/CasaOS-CLI/codegen/app_management"
	"github.com/go-viper/mapstructure/v2"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

// appManagementListAppsCmd represents the appManagementListApps command
var appManagementListAppsCmd = &cobra.Command{
	Use:     "apps",
	Short:   "list locally installed apps",
	Aliases: []string{"app"},
	RunE: func(cmd *cobra.Command, args []string) error {
		rootURL, err := rootCmd.PersistentFlags().GetString(FlagRootURL)
		if err != nil {
			return err
		}

		url := fmt.Sprintf("http://%s/%s", rootURL, BasePathAppManagement)

		client, err := app_management.NewClientWithResponses(url)
		if err != nil {
			return err
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		response, err := client.MyComposeAppList(ctx)
		if err != nil {
			return err
		}
		defer response.Body.Close()

		buf, err := io.ReadAll(response.Body)
		if err != nil {
			return err
		}

		if response.StatusCode != http.StatusOK {
			var baseResponse app_management.BaseResponse
			if err := json.Unmarshal(buf, &baseResponse); err != nil {
				body, err := io.ReadAll(response.Body)
				if err != nil {
					return err
				}

				message := string(body)
				if message == "" {
					message = "is the casaos-app-management service running?"
				}

				return fmt.Errorf("%s - %s", response.Status, message)
			}

			message := "(empty response body)"
			if baseResponse.Message != nil {
				message = *baseResponse.Message
			}

			return fmt.Errorf("%s - %s", response.Status, message)
		}

		return writeAppList(cmd.OutOrStdout(), buf)
	},
}

// appListEntry holds the fields of `GET /compose` entries that the list shows.
type appListEntry struct {
	Status  string `json:"status"`
	Compose struct {
		Services map[string]struct {
			Image string `json:"image"`
		} `json:"services"`
	} `json:"compose"`
	StoreInfo *struct {
		Scheme      string            `json:"scheme"`
		Hostname    string            `json:"hostname"`
		PortMap     string            `json:"port_map"`
		Index       string            `json:"index"`
		Description map[string]string `json:"description"`
	} `json:"store_info"`
}

func writeAppList(out io.Writer, buf []byte) error {
	var body struct {
		Data map[string]appListEntry `json:"data"`
	}
	if err := json.Unmarshal(buf, &body); err != nil {
		return err
	}

	w := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	defer w.Flush()

	fmt.Fprintln(w, "APPID\tSTATUS\tWEB UI\tIMAGES\tDESCRIPTION")
	fmt.Fprintln(w, "-----\t------\t------\t------\t-----------")

	for _, id := range slices.Sorted(maps.Keys(body.Data)) {
		app := body.Data[id]

		images := []string{}
		for _, name := range slices.Sorted(maps.Keys(app.Compose.Services)) {
			if image := app.Compose.Services[name].Image; image != "" {
				images = append(images, image)
			}
		}

		storeInfo := app.StoreInfo
		if storeInfo == nil {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
				id,
				app.Status,
				"n/a",
				strings.Join(images, ","),
				"(not a CasaOS compose app)",
			)
			continue
		}

		scheme := "http"
		if storeInfo.Scheme != "" {
			scheme = storeInfo.Scheme
		}

		host, err := hostname()
		if err != nil {
			return err
		}
		if storeInfo.Hostname != "" {
			host = storeInfo.Hostname
		}

		portMap := "unknown"
		if storeInfo.PortMap != "" {
			portMap = storeInfo.PortMap
		}

		webUI := fmt.Sprintf("%s://%s:%s/%s",
			scheme,
			host,
			portMap,
			strings.TrimLeft(storeInfo.Index, "/"),
		)

		description := map[string]string{
			DefaultLanguage: "No description available",
		}
		maps.Copy(description, storeInfo.Description)

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			id,
			app.Status,
			webUI,
			strings.Join(images, ","),
			trim(
				lo.If(
					description[DefaultLanguage] != "", description[DefaultLanguage],
				).Else(
					lo.Values(description)[0],
				),
				78,
			),
		)
	}

	return nil
}

func init() {
	appManagementListCmd.AddCommand(appManagementListAppsCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// appManagementListAppsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// appManagementListAppsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func composeAppStoreInfo(composeApp interface{}) (*app_management.ComposeAppStoreInfo, error) {
	composeAppMapStruct, ok := composeApp.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("app is not a map[string]interface{}")
	}

	_, ok = composeAppMapStruct["store_info"]
	if !ok {
		return nil, fmt.Errorf("app does not have \"store_info\"")
	}

	composeAppStoreInfoMapStruct, ok := composeAppMapStruct["store_info"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("app[\"store_info\"] is not a map[string]interface{}")
	}

	composeAppStoreInfo := &app_management.ComposeAppStoreInfo{}

	if err := mapstructure.Decode(composeAppStoreInfoMapStruct, composeAppStoreInfo); err != nil {
		return nil, err
	}

	return composeAppStoreInfo, nil
}

func hostname() (string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	for _, i := range ifaces {
		addrs, err := i.Addrs()
		if err != nil {
			return "", err
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			if ip != nil && !ip.IsLoopback() && ip.To4() != nil {
				return ip.String(), nil
			}
		}
	}

	return "", fmt.Errorf("could not find hostname")
}
