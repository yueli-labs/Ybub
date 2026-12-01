package conf

import (
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
	"ybub/internal/credential"
	"ybub/internal/safefile"
	"ybub/models"
)

type legacyServer struct {
	models.Server `yaml:",inline"`
	Plaintext     string `yaml:"password"`
}

// Migrate each file independently. Its original bytes remain until every new key has been read back.
func migratePasswords(path string) ([]models.Server, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var legacy struct {
		Servers []legacyServer `yaml:"servers"`
	}
	if err := yaml.Unmarshal(b, &legacy); err != nil {
		return nil, fmt.Errorf("无法读取配置 %s，请检查 YAML 格式", path)
	}
	servers := make([]models.Server, len(legacy.Servers))
	needed := false
	for i, item := range legacy.Servers {
		servers[i] = item.Server
		servers[i].Password = item.Plaintext
		needed = needed || item.Plaintext != ""
	}
	if !needed {
		return servers, nil
	}
	// Retain other YAML fields, including project metadata unknown to this version.
	var doc struct {
		Servers []map[string]any `yaml:"servers"`
		Other   map[string]any   `yaml:",inline"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, errors.New("旧配置格式无法迁移")
	}
	staged, err := stagePasswords(servers)
	if err != nil {
		return nil, err
	}
	for i, s := range servers {
		delete(doc.Servers[i], "password")
		if s.CredentialRef != "" {
			doc.Servers[i]["credentialRef"] = s.CredentialRef
		}
	}
	out, err := yaml.Marshal(doc)
	if err == nil {
		err = safefile.Write(path, out)
	}
	if err != nil {
		return nil, errors.Join(err, discard(staged))
	}
	return servers, nil
}

func stagePasswords(servers []models.Server) ([]models.Server, error) {
	var staged []models.Server
	for i, s := range servers {
		if s.Password == "" {
			continue
		}
		s, err := credential.Stage(s)
		if err != nil {
			return nil, errors.Join(err, discard(staged))
		}
		servers[i] = s
		staged = append(staged, s)
	}
	return staged, nil
}

func discard(servers []models.Server) error {
	var result error
	for _, s := range servers {
		result = errors.Join(result, credential.Delete(s))
	}
	return result
}
