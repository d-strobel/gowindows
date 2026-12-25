package dns_test

import (
	"os"
	"strconv"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/d-strobel/gowindows/v2/connection/ssh"
	"github.com/d-strobel/gowindows/v2/connection/winrm"
	"github.com/d-strobel/gowindows/v2/windows/dns"
	"github.com/stretchr/testify/suite"
)

// The DNS zone of the Active-Directory test machine.
const testZone = "vagrant.local"

// Acceptance test suite for all dns functions.
type DnsAccTestSuite struct {
	suite.Suite

	// Fixtures
	host      string
	username  string
	password  string
	winRMPort int
	sshPort   int
	clients   []dns.Client
}

// SetupSuite setups the acceptance test suite for all dns functions.
// We ensure that all commands return the same output with WinRM and SSH.
// The DNS server role is only installed on the Active-Directory host.
func (suite *DnsAccTestSuite) SetupSuite() {
	var err error

	// Load environment variables
	suite.host = os.Getenv("GOWINDOWS_TEST_AD_HOST")
	suite.Require().NotEmpty(suite.host, "Environment variable not set: GOWINDOWS_TEST_AD_HOST")

	suite.username = os.Getenv("GOWINDOWS_TEST_AD_USERNAME_PRE2K")
	suite.Require().NotEmpty(suite.username, "Environment variable not set: GOWINDOWS_TEST_AD_USERNAME_PRE2K")

	suite.password = os.Getenv("GOWINDOWS_TEST_AD_PASSWORD")
	suite.Require().NotEmpty(suite.password, "Environment variable not set: GOWINDOWS_TEST_AD_PASSWORD")

	suite.winRMPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_AD_WINRM_HTTP_PORT"))
	suite.Require().NoError(err)

	suite.sshPort, err = strconv.Atoi(os.Getenv("GOWINDOWS_TEST_AD_SSH_PORT"))
	suite.Require().NoError(err)

	// Setup WinRM connection
	// The test machine refuses unencrypted messages, Kerberos encrypts them over HTTP.
	// The KDC runs on the same address as the other services, see docker/compose.yml.
	winRMConfig := &winrm.Config{
		Host:     suite.host,
		Username: "vagrant",
		Password: suite.password,
		Port:     suite.winRMPort,
		Kerberos: &kerberos.Config{
			KDCs:  []string{suite.host + ":2088"},
			Realm: "VAGRANT.LOCAL",
			SPN:   "HTTP/win2022ad.vagrant.local",
		},
	}
	winRMConn, err := winrm.NewConnection(winRMConfig)
	suite.Require().NoError(err)
	suite.clients = append(suite.clients, *dns.NewClient(winRMConn))

	// Setup SSH connection
	sshConfig := &ssh.Config{
		Host:     suite.host,
		Username: suite.username,
		Password: suite.password,
		Port:     suite.sshPort,
		Insecure: true,
	}
	sshConn, err := ssh.NewConnection(sshConfig)
	suite.Require().NoError(err)
	suite.clients = append(suite.clients, *dns.NewClient(sshConn))
}

func (suite *DnsAccTestSuite) TearDownSuite() {
	// Close connections
	for _, c := range suite.clients {
		_ = c.Connection.Close()
	}
}

func TestDnsAccTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	suite.Run(t, &DnsAccTestSuite{})
}
