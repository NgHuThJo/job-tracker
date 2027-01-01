package misc

import "fmt"

const currentAPIVersion = "v1"

func GetCurrentAPIVersion() string {
	return fmt.Sprintf("/api/%s", currentAPIVersion)
}
