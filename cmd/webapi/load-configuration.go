package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/ardanlabs/conf/v3"
	"gopkg.in/yaml.v3"
)

// defaultConfigPath is the value of the conf default of Config.Path below: a
// missing file there is not an error.
const defaultConfigPath = "/conf/config.yml"

// WebAPIConfiguration describes the web API configuration. This structure is
// automatically parsed by loadConfiguration and values from flags, environment
// variable or configuration file will be loaded.
type WebAPIConfiguration struct {
	Config struct {
		Path string `conf:"default:/conf/config.yml"`
	}
	Web struct {
		APIHost         string        `conf:"default:0.0.0.0:3000"`
		ReadTimeout     time.Duration `conf:"default:5s"`
		WriteTimeout    time.Duration `conf:"default:5s"`
		ShutdownTimeout time.Duration `conf:"default:5s"`
	}
	Debug bool
	DB    struct {
		// Driver must be "postgres": PostgreSQL is the only supported database.
		Driver string
		// DSN is the PostgreSQL connection string, e.g.
		// postgres://user:password@localhost:5432/decaf?sslmode=disable
		DSN string `conf:"mask"`
	}
	// S3 configures the S3-compatible object storage. All the fields are
	// required. The env and flag names are set explicitly because the conf
	// library would otherwise split "S3" into "S_3".
	S3 struct {
		// Endpoint is the S3 API URL, including the scheme (http:// or https://),
		// e.g. http://localhost:3900. It is used both by the backend and for
		// generating presigned URLs.
		Endpoint string `conf:"env:S3_ENDPOINT,flag:s3-endpoint"`
		// Region is used for signing requests (for Garage, it is the s3_region
		// value in garage.toml).
		Region string `conf:"env:S3_REGION,flag:s3-region"`
		// Bucket is the name of the bucket where files are stored.
		Bucket string `conf:"env:S3_BUCKET,flag:s3-bucket"`
		// AccessKeyID and SecretAccessKey are the credentials of the access key.
		AccessKeyID     string `conf:"env:S3_ACCESS_KEY_ID,flag:s3-access-key-id"`
		SecretAccessKey string `conf:"mask,env:S3_SECRET_ACCESS_KEY,flag:s3-secret-access-key"`
	}
	Uploads struct {
		// MaxSize is the maximum size of an uploaded file, in bytes (default
		// 100 MB).
		MaxSize int64 `conf:"default:104857600"`
		// Expiration is how long an uploaded but unused file is kept before the
		// backend deletes it.
		Expiration time.Duration `conf:"default:24h"`
	}
}

// loadConfiguration creates a WebAPIConfiguration starting from flags,
// environment variables and configuration file. It works by loading environment
// variables first, then update the config using command line flags, finally
// loading the configuration file (specified in WebAPIConfiguration.Config.Path).
// So, CLI parameters will override the environment, and configuration file will
// override everything. Note that the configuration file can be specified only
// via CLI or environment variable.
func loadConfiguration() (WebAPIConfiguration, error) {
	var cfg WebAPIConfiguration

	// Try to load configuration from environment variables and command line
	// switches.
	usage, err := conf.Parse("CFG", &cfg)
	if err != nil {
		if errors.Is(err, conf.ErrHelpWanted) {
			fmt.Println(usage) //nolint:forbidigo
			return cfg, conf.ErrHelpWanted
		}
		return cfg, fmt.Errorf("parsing config: %w", err)
	}

	// Override values from YAML if specified. The default path is allowed to be
	// missing (k8s/compose may not mount it), but a path passed explicitly
	// (--config-path or CFG_CONFIG_PATH) must exist: silently using the defaults
	// would hide a typo or a wrong working directory.
	fp, err := os.Open(cfg.Config.Path)
	if os.IsNotExist(err) && cfg.Config.Path != defaultConfigPath {
		wd, _ := os.Getwd()
		return cfg, fmt.Errorf("config file %q not found (working directory: %s): %w", cfg.Config.Path, wd, err)
	}
	if err != nil && !os.IsNotExist(err) {
		return cfg, fmt.Errorf("can't read the config file, while it exists: %w", err)
	} else if err == nil {
		yamlFile, err := io.ReadAll(fp)
		if err != nil {
			return cfg, fmt.Errorf("can't read config file: %w", err)
		}
		err = yaml.Unmarshal(yamlFile, &cfg)
		if err != nil {
			return cfg, fmt.Errorf("can't unmarshal config file: %w", err)
		}
		_ = fp.Close()
	}

	if err := validateConfiguration(cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// validateConfiguration checks the required settings and reports all the
// missing ones at once.
func validateConfiguration(cfg WebAPIConfiguration) error {
	var missing []string
	required := []struct {
		name  string
		value string
	}{
		{"CFG_DB_DRIVER", cfg.DB.Driver},
		{"CFG_DB_DSN", cfg.DB.DSN},
		{"CFG_S3_ENDPOINT", cfg.S3.Endpoint},
		{"CFG_S3_REGION", cfg.S3.Region},
		{"CFG_S3_BUCKET", cfg.S3.Bucket},
		{"CFG_S3_ACCESS_KEY_ID", cfg.S3.AccessKeyID},
		{"CFG_S3_SECRET_ACCESS_KEY", cfg.S3.SecretAccessKey},
	}
	for _, r := range required {
		if r.value == "" {
			missing = append(missing, r.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required configuration: %s", strings.Join(missing, ", "))
	}
	if !strings.EqualFold(cfg.DB.Driver, "postgres") {
		return fmt.Errorf("unsupported database driver %q: only \"postgres\" is supported", cfg.DB.Driver)
	}
	return nil
}
