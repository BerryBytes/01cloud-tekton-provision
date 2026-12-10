package helper

import (
	"os"
	"strings"

	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v2"
	"k8s.io/client-go/discovery"
	"k8s.io/utils/strings/slices"
)

func GetHelmFileWithClusterVersion(helmfile, version string) (string, string, error) {
	var helmMap map[string]interface{}
	err := yaml.Unmarshal([]byte(helmfile), &helmMap)
	if err != nil {
		logrus.Error("error while unmarshalling helmfile bytes :: ", err)
		return "", "", err
	}
	basePath := helmMap["repositories"].([]interface{})[0].(map[interface{}]interface{})["url"].(string) + "/" + version
	helmMap["repositories"].([]interface{})[0].(map[interface{}]interface{})["url"] = basePath
	logrus.Debug("The updated helm string is :: ", helmMap)
	helmByte, _ := yaml.Marshal(helmMap)
	return string(helmByte), basePath, nil
}

func GetSupportedClusterVersion(dis discovery.DiscoveryInterface) string {
	availableClusterVersion := strings.Split(os.Getenv("CLUSTER_VERSIONS"), ",")
	version := availableClusterVersion[0]
	ver, err := dis.ServerVersion()
	if err != nil {
		logrus.Error("error from server version :: ", err)
		return version
	}
	clusterVersion := ver.GitVersion
	logrus.Debug("cluster version :: ", clusterVersion)
	splitVersion := strings.Split(clusterVersion, ".")
	if len(splitVersion) > 1 {
		mergeVersion := strings.Join([]string{splitVersion[0], splitVersion[1]}, ".")
		if slices.Contains(availableClusterVersion, mergeVersion) {
			version = mergeVersion
		}
	}
	return version
}
