package dhcp_test

import (
	"os"
	"strconv"
	"testing"

	"github.com/d-strobel/gowindows/v2/connection/kerberos"
	"github.com/d-strobel/gowindows/v2/connection/ssh"
	"github.com/d-strobel/gowindows/v2/connection/winrm"
	"github.com/d-strobel/gowindows/v2/windows/dhcp"
	"github.com/stretchr/testify/suite"
)

// Acceptance test suite for all dhcp functions.
type DhcpAccTestSuite struct {
	suite.Suite

	// Fixtures
	host      string
	username  string
	password  string
	winRMPort int
	sshPort   int
	clients   []dhcp.Client

	// standalone is the workgroup server, the failover partner of the Active-Directory host.
	standalone dhcp.Client
}

// SetupSuite setups the acceptance test suite for all dhcp functions.
// We ensure that all commands return the same output with WinRM and SSH.
// Only the failover tests use the standalone server, see docker/oem/dhcp.ps1.
func (suite *DhcpAccTestSuite) SetupSuite() {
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
	suite.clients = append(suite.clients, *dhcp.NewClient(winRMConn))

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
	suite.clients = append(suite.clients, *dhcp.NewClient(sshConn))

	// Setup SSH connection to the standalone server.
	// Password authentication is required: a failover needs credentials to access the partner.
	host := os.Getenv("GOWINDOWS_TEST_HOST")
	suite.Require().NotEmpty(host, "Environment variable not set: GOWINDOWS_TEST_HOST")

	username := os.Getenv("GOWINDOWS_TEST_USERNAME")
	suite.Require().NotEmpty(username, "Environment variable not set: GOWINDOWS_TEST_USERNAME")

	password := os.Getenv("GOWINDOWS_TEST_PASSWORD")
	suite.Require().NotEmpty(password, "Environment variable not set: GOWINDOWS_TEST_PASSWORD")

	sshPort, err := strconv.Atoi(os.Getenv("GOWINDOWS_TEST_SSH_PORT"))
	suite.Require().NoError(err)

	standaloneConn, err := ssh.NewConnection(&ssh.Config{
		Host:     host,
		Username: username,
		Password: password,
		Port:     sshPort,
		Insecure: true,
	})
	suite.Require().NoError(err)
	suite.standalone = *dhcp.NewClient(standaloneConn)
}

func (suite *DhcpAccTestSuite) TearDownSuite() {
	// Close connections
	for _, c := range suite.clients {
		_ = c.Connection.Close()
	}
	_ = suite.standalone.Connection.Close()
}

func TestDhcpAccTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	suite.Run(t, &DhcpAccTestSuite{})
}
