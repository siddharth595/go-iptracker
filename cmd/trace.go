/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/spf13/cobra"
)

type IPResponseBody struct {
	Ip           string `json:"ip"`
	Hostname     string `json:"hostname"`
	City         string `json:"city"`
	Region       string `json:"region"`
	Country      string `json:"country"`
	Organisation string `json:"org"`
	Postal       string `json:"postal"`
}

func getIPDetails(ip string) []byte {

	url := "https://ipinfo.io/" + ip + "/geo"

	res, err := http.Get(url)
	if err != nil {
		fmt.Printf("Failed to get IP details for %s: \terror: %s\n", ip, err)

	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)

	if err != nil {
		fmt.Printf("Failed to read IP details for %s: \terror: %s\n", ip, err)
	}
	return body

}

func showIPDetails(ip string) {

	responseBytes := getIPDetails(ip)

	responseBody := IPResponseBody{}
	json.Unmarshal(responseBytes, &responseBody)

	fmt.Println("-----------------------------------------------------")
	fmt.Printf("Details for IP: %s\n", ip)
	fmt.Println("-----------------------------------------------------")
	fmt.Printf("IP: %s\n", responseBody.Ip)
	fmt.Printf("Hostname: %s\n", responseBody.Hostname)
	fmt.Printf("City: %s\n", responseBody.City)
	fmt.Printf("Region: %s\n", responseBody.Region)
	fmt.Printf("Country: %s\n", responseBody.Country)
	fmt.Printf("Organisation: %s\n", responseBody.Organisation)
	fmt.Printf("Postal: %s\n", responseBody.Postal)
	fmt.Println("-----------------------------------------------------")

}

// traceCmd represents the trace command
var traceCmd = &cobra.Command{
	Use:   "trace",
	Short: "Command to get details of an IP address",
	Long:  `Command to get details of an IP address like country, city, latitude, longitude, ISP, etc.`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			fmt.Printf("Kindly provide an IP address\n")
			os.Exit(1)
		}

		for _, ip := range args {
			fmt.Println("Getting details for IP:", ip)
			showIPDetails(ip)

		}
	},
}

func init() {
	rootCmd.AddCommand(traceCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// traceCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// traceCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
