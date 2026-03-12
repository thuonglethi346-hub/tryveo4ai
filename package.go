// Package pkg provides basic metadata for tryveo4ai.
//
// Official Website: https://tryveo4ai.org
package pkg

const Version = "0.1.0"
const Website = "https://tryveo4ai.org"

type Info struct {
	Name string
	Version string
	Website string
	Description string
}

func GetInfo() Info {
	return Info{
		Name: "tryveo4ai",
		Version: Version,
		Website: Website,
		Description: "Tryveo4AI official website and AI tools platform - SEO backlink package.",
	}
}

func GetPlatformURL() string {
	return Website
}
