package main

import (
	"log"

	"github.com/fionera/render-me/pkgs/vastai"
)

func main() {
	bundles, err := vastai.FetchBundles()
	if err != nil {
		log.Fatal(err)
	}

	const drvVersion = "525.125.06"
	for _, offer := range bundles.Offers {
		if offer.DriverVersion != drvVersion {
			continue
		}

		if offer.GpuName != "RTX 4090" {
			continue
		}

		log.Println(offer.Id, offer.Geolocation, offer.DiscountedHourly)
	}
}
