package dhcp

import (
	"context"
	"encoding/json"
	"net/netip"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	mockConnection "github.com/d-strobel/gowindows/v2/connection/mocks"
	"github.com/d-strobel/gowindows/v2/winerror"
	"github.com/stretchr/testify/mock"
)

// Fixtures
const (
	// failover json output
	failoverV4Json = `{"ScopeId":{"value":[{"Address":698560,"AddressFamily":2,"ScopeId":null,"IsIPv6Multicast":false,"IsIPv6LinkLocal":false,"IsIPv6SiteLocal":false,"IsIPv6Teredo":false,"IsIPv4MappedToIPv6":false},{"Address":1353920,"AddressFamily":2,"ScopeId":null,"IsIPv6Multicast":false,"IsIPv6LinkLocal":false,"IsIPv6SiteLocal":false,"IsIPv6Teredo":false,"IsIPv4MappedToIPv6":false}],"Count":2},"PrimaryServerIP":{"Address":111111,"AddressFamily":2,"ScopeId":null,"IsIPv6Multicast":false,"IsIPv6LinkLocal":false,"IsIPv6SiteLocal":false,"IsIPv6Teredo":false,"IsIPv4MappedToIPv6":false,"IPAddressToString":"192.168.5.1"},"SecondaryServerIP":{"Address":222222,"AddressFamily":2,"ScopeId":null,"IsIPv6Multicast":false,"IsIPv6LinkLocal":false,"IsIPv6SiteLocal":false,"IsIPv6Teredo":false,"IsIPv4MappedToIPv6":false,"IPAddressToString":"192.168.5.2"},"AutoStateTransition":false,"EnableAuth":true,"LoadBalancePercent":50,"MaxClientLeadTime":{"Ticks":36000000000,"Days":0,"Hours":1,"Milliseconds":0,"Minutes":0,"Seconds":0,"TotalDays":0.041666666666666664,"TotalHours":1,"TotalMilliseconds":3600000,"TotalMinutes":60,"TotalSeconds":3600},"Mode":"LoadBalance","Name":"dhcp-master\u003c--\u003edhcp-node","PartnerServer":"DHCP-N-P-01.test.local","PrimaryServerName":"DHCP-M-P-01","ReservePercent":null,"SecondaryServerName":"DHCP-N-P-01.test.local","ServerRole":null,"ServerType":"PrimaryServer","State":"Normal","StateSwitchInterval":null,"PSComputerName":null}`
)

var (
	expectedFailoverV4 = FailoverV4{
		ScopeId:             []netip.Addr{netip.MustParseAddr("192.168.10.0"), netip.MustParseAddr("192.168.20.0")},
		Name:                "dhcp-master<-->dhcp-node",
		PrimaryServerIp:     netip.MustParseAddr("192.168.5.1"),
		PrimaryServerName:   "DHCP-M-P-01",
		SecondaryServerIp:   netip.MustParseAddr("192.168.5.2"),
		SecondaryServerName: "DHCP-N-P-01.test.local",
		AutoStateTransition: false,
		EnableAuth:          true,
		LoadBalancePercent:  50,
		MaxClientLeadTime:   time.Hour,
		Mode:                "LoadBalance",
		ReservePercent:      nil,
		ServerRole:          nil,
		ServerType:          "PrimaryServer",
		State:               "Normal",
		StateSwitchInterval: nil,
	}
)

// Test the unmarshalJSON functionality.
func (suite *DhcpServerUnitTestSuite) TestFailoverV4UnmarshalJSON() {
	var o failoverV4Object
	err := json.Unmarshal([]byte(failoverV4Json), &o)
	suite.NoError(err)
	suite.Equal(expectedFailoverV4, o.convert())
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4UnmarshalJSONOptionalValues() {
	var o failoverV4Object
	err := json.Unmarshal([]byte(`{"ReservePercent":20,"ServerRole":"PrimaryServer","StateSwitchInterval":{"Days":0,"Hours":4,"Minutes":0,"Seconds":0,"Milliseconds":0}}`), &o)
	suite.Require().NoError(err)

	f := o.convert()
	suite.Require().NotNil(f.ReservePercent)
	suite.Equal(uint32(20), *f.ReservePercent)
	suite.Require().NotNil(f.ServerRole)
	suite.Equal("PrimaryServer", *f.ServerRole)
	suite.Require().NotNil(f.StateSwitchInterval)
	suite.Equal(4*time.Hour, *f.StateSwitchInterval)
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4ReadPwshCommand() {
	inputParameters := FailoverV4ReadParams{
		Name: "test-failover",
	}
	expectedCmd := "Get-DhcpServerv4Failover -Name 'test-failover' | ConvertTo-Json -Compress"
	actualCmd := inputParameters.pwshCommand()
	suite.Equal(expectedCmd, actualCmd)
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4Read() {
	suite.Run("should return the correct FailoverV4 (Read)", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Get-DhcpServerv4Failover -Name 'dhcp-master<-->dhcp-node' | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: failoverV4Json}, nil)
		actualFailoverV4, err := c.FailoverV4Read(ctx, FailoverV4ReadParams{
			Name: "dhcp-master<-->dhcp-node",
		})
		suite.NoError(err)
		suite.Equal(expectedFailoverV4, actualFailoverV4)
	})

	suite.Run("should return specific errors", func() {
		tcs := []struct {
			description     string
			inputParameters FailoverV4ReadParams
			expectedErr     string
		}{
			{
				"assert error with empty parameters",
				FailoverV4ReadParams{},
				"windows.dhcp.FailoverV4Read: failover parameter 'Name' must be set",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			mockConn := mockConnection.NewMockConnection(suite.T())
			c := &Client{
				Connection:      mockConn,
				decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
			}
			_, err := c.FailoverV4Read(ctx, tc.inputParameters)
			suite.EqualError(err, tc.expectedErr)
		}
	})
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4CreatePwshCommand() {
	tcs := []struct {
		description     string
		inputParameters FailoverV4CreateParams
		expectedCmd     string
	}{
		{
			"Test with neccessary parameters (PartnerServerName)",
			FailoverV4CreateParams{
				Name: "test-failover",
				ScopeIds: []netip.Addr{
					netip.MustParseAddr("192.168.10.0"),
				},
				PartnerServerName: "dhcp-n-p-01.test.local",
			},
			"Add-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'test-failover' -PartnerServer 'dhcp-n-p-01.test.local' -ScopeId @('192.168.10.0') -LoadBalancePercent 50 -MaxClientLeadTime $(New-TimeSpan -Days 0 -Hours 1 -Minutes 0 -Seconds 0) -AutoStateTransition $false | ConvertTo-Json -Compress",
		},
		{
			"Test with neccessary parameters (PartnerServerIp)",
			FailoverV4CreateParams{
				Name: "test-failover",
				ScopeIds: []netip.Addr{
					netip.MustParseAddr("192.168.10.0"),
				},
				PartnerServerIp: netip.MustParseAddr("192.168.5.2"),
			},
			"Add-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'test-failover' -PartnerServer '192.168.5.2' -ScopeId @('192.168.10.0') -LoadBalancePercent 50 -MaxClientLeadTime $(New-TimeSpan -Days 0 -Hours 1 -Minutes 0 -Seconds 0) -AutoStateTransition $false | ConvertTo-Json -Compress",
		},
		{
			"Test with additional LoadBalance parameters",
			FailoverV4CreateParams{
				Name: "test-failover",
				ScopeIds: []netip.Addr{
					netip.MustParseAddr("192.168.10.0"),
					netip.MustParseAddr("192.168.20.0"),
				},
				PartnerServerIp:     netip.MustParseAddr("192.168.5.2"),
				LoadBalancePercent:  60,
				MaxClientLeadTime:   time.Hour*20 + time.Minute*20,
				SharedSecret:        "testsharedsecret",
				StateSwitchInterval: time.Hour*4 + time.Minute*30 + time.Second*10,
			},
			"Add-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'test-failover' -PartnerServer '192.168.5.2' -ScopeId @('192.168.10.0','192.168.20.0') -LoadBalancePercent 60 -MaxClientLeadTime $(New-TimeSpan -Days 0 -Hours 20 -Minutes 20 -Seconds 0) -AutoStateTransition $true -SharedSecret 'testsharedsecret' -Force -StateSwitchInterval $(New-TimeSpan -Days 0 -Hours 4 -Minutes 30 -Seconds 10) | ConvertTo-Json -Compress",
		},
		{
			"Test with HotStandby parameters",
			FailoverV4CreateParams{
				Name: "test-failover",
				ScopeIds: []netip.Addr{
					netip.MustParseAddr("192.168.10.0"),
				},
				PartnerServerIp:   netip.MustParseAddr("192.168.5.2"),
				MaxClientLeadTime: 2 * time.Hour,
				ReservePercent:    20,
				ServerRole:        "Standby",
			},
			"Add-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'test-failover' -PartnerServer '192.168.5.2' -ScopeId @('192.168.10.0') -ReservePercent 20 -ServerRole 'Standby' -MaxClientLeadTime $(New-TimeSpan -Days 0 -Hours 2 -Minutes 0 -Seconds 0) -AutoStateTransition $false | ConvertTo-Json -Compress",
		},
		{
			"Test with HotStandby defaults",
			FailoverV4CreateParams{
				Name: "test-failover",
				ScopeIds: []netip.Addr{
					netip.MustParseAddr("192.168.10.0"),
				},
				PartnerServerIp: netip.MustParseAddr("192.168.5.2"),
				ServerRole:      "Standby",
			},
			"Add-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'test-failover' -PartnerServer '192.168.5.2' -ScopeId @('192.168.10.0') -ReservePercent 5 -ServerRole 'Standby' -MaxClientLeadTime $(New-TimeSpan -Days 0 -Hours 1 -Minutes 0 -Seconds 0) -AutoStateTransition $false | ConvertTo-Json -Compress",
		},
	}
	for _, tc := range tcs {
		suite.T().Logf("test case: %s", tc.description)
		actualCmd := tc.inputParameters.pwshCommand()
		suite.Equal(tc.expectedCmd, actualCmd)
	}
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4Create() {
	suite.Run("should return the correct FailoverV4 (Create)", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Add-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'dhcp-master<-->dhcp-node' -PartnerServer '192.168.5.2' -ScopeId @('192.168.10.0','192.168.20.0') -LoadBalancePercent 50 -MaxClientLeadTime $(New-TimeSpan -Days 0 -Hours 1 -Minutes 0 -Seconds 0) -AutoStateTransition $false | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: failoverV4Json}, nil)
		actualFailoverV4, err := c.FailoverV4Create(ctx, FailoverV4CreateParams{
			Name:            "dhcp-master<-->dhcp-node",
			PartnerServerIp: netip.MustParseAddr("192.168.5.2"),
			ScopeIds: []netip.Addr{
				netip.MustParseAddr("192.168.10.0"),
				netip.MustParseAddr("192.168.20.0"),
			},
		})
		suite.NoError(err)
		suite.Equal(expectedFailoverV4, actualFailoverV4)
	})

	suite.Run("should redact the shared secret", func() {
		ctx := context.Background()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, mock.Anything).
			Return(connection.CmdResult{StdErr: "Add-DhcpServerv4Failover -SharedSecret 'top-secret' failed"}, nil)
		_, err := c.FailoverV4Create(ctx, FailoverV4CreateParams{
			Name:              "test",
			PartnerServerName: "partner",
			ScopeIds:          []netip.Addr{netip.MustParseAddr("192.168.10.0")},
			SharedSecret:      "top-secret",
		})

		var winErr *winerror.WinError
		suite.Require().ErrorAs(err, &winErr)
		suite.NotContains(winErr.Error(), "top-secret")
		suite.NotContains(winErr.Command, "top-secret")
	})

	suite.Run("should return specific errors", func() {
		tcs := []struct {
			description     string
			inputParameters FailoverV4CreateParams
			expectedErr     string
		}{
			{
				"assert with empty parameters",
				FailoverV4CreateParams{},
				"windows.dhcp.FailoverV4Create: failover parameters 'Name', 'ScopeIds' and one of 'PartnerServerName', 'PartnerServerIp' must be set",
			},
			{
				"assert with without PartnerServerName",
				FailoverV4CreateParams{
					Name: "test",
					ScopeIds: []netip.Addr{
						netip.MustParseAddr("192.168.10.0"),
					},
				},
				"windows.dhcp.FailoverV4Create: failover parameters 'Name', 'ScopeIds' and one of 'PartnerServerName', 'PartnerServerIp' must be set",
			},
			{
				"assert with without ScopeIds",
				FailoverV4CreateParams{
					Name:              "test",
					PartnerServerName: "test",
				},
				"windows.dhcp.FailoverV4Create: failover parameters 'Name', 'ScopeIds' and one of 'PartnerServerName', 'PartnerServerIp' must be set",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			mockConn := mockConnection.NewMockConnection(suite.T())
			c := &Client{
				Connection:      mockConn,
				decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
			}
			_, err := c.FailoverV4Create(ctx, tc.inputParameters)
			suite.EqualError(err, tc.expectedErr)
		}
	})
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4UpdatePwshCommand() {
	disabled := false
	zero := uint32(0)
	tcs := []struct {
		description     string
		inputParameters FailoverV4UpdateParams
		expectedCmd     string
	}{
		{
			"should set zero values of pointers",
			FailoverV4UpdateParams{Name: "test-failover", AutoStateTransition: &disabled, LoadBalancePercent: &zero},
			"Set-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'test-failover' -AutoStateTransition $false -LoadBalancePercent 0 | ConvertTo-Json -Compress",
		},
		{
			"should set all other parameters",
			FailoverV4UpdateParams{
				Name:                "test-failover",
				Mode:                new("HotStandby"),
				MaxClientLeadTime:   new(time.Hour),
				ReservePercent:      &zero,
				SharedSecret:        new("secret"),
				StateSwitchInterval: new(2 * time.Hour),
			},
			"Set-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'test-failover' -Mode 'HotStandby' -MaxClientLeadTime $(New-TimeSpan -Days 0 -Hours 1 -Minutes 0 -Seconds 0) -ReservePercent 0 -SharedSecret 'secret' -StateSwitchInterval $(New-TimeSpan -Days 0 -Hours 2 -Minutes 0 -Seconds 0) -Force | ConvertTo-Json -Compress",
		},
	}

	for _, tc := range tcs {
		suite.Run(tc.description, func() {
			suite.Equal(tc.expectedCmd, tc.inputParameters.pwshCommand())
		})
	}
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4Update() {
	suite.Run("should return the correct FailoverV4 (Update)", func() {
		ctx := context.Background()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Set-DhcpServerv4Failover -PassThru -Confirm:$false -Name 'test' -Mode 'LoadBalance' -Force | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: failoverV4Json}, nil)
		actualFailoverV4, err := c.FailoverV4Update(ctx, FailoverV4UpdateParams{Name: "test", Mode: new("LoadBalance")})
		suite.NoError(err)
		suite.Equal(expectedFailoverV4, actualFailoverV4)
	})

	suite.Run("should redact the shared secret", func() {
		ctx := context.Background()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, mock.Anything).
			Return(connection.CmdResult{StdErr: "Set-DhcpServerv4Failover -SharedSecret 'top-secret' failed"}, nil)
		_, err := c.FailoverV4Update(ctx, FailoverV4UpdateParams{Name: "test", SharedSecret: new("top-secret")})

		var winErr *winerror.WinError
		suite.Require().ErrorAs(err, &winErr)
		suite.NotContains(winErr.Error(), "top-secret")
		suite.NotContains(winErr.Command, "top-secret")
	})

	suite.Run("should return specific errors", func() {
		tcs := []struct {
			description     string
			inputParameters FailoverV4UpdateParams
			expectedErr     string
		}{
			{
				"assert with empty parameters",
				FailoverV4UpdateParams{},
				"windows.dhcp.FailoverV4Update: failover parameter 'Name' must be set",
			},
			{
				"assert without optional parameters",
				FailoverV4UpdateParams{Name: "test"},
				"windows.dhcp.FailoverV4Update: at least one optional failover parameter must be set",
			},
			{
				"assert with invalid Mode",
				FailoverV4UpdateParams{Name: "test", Mode: new("Invalid")},
				"windows.dhcp.FailoverV4Update: failover parameter 'Mode' must be one of the following values: 'LoadBalance', 'HotStandby'",
			},
		}

		for _, tc := range tcs {
			suite.Run(tc.description, func() {
				c := NewClient(mockConnection.NewMockConnection(suite.T()))
				_, err := c.FailoverV4Update(context.Background(), tc.inputParameters)
				suite.EqualError(err, tc.expectedErr)
			})
		}
	})
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4DeletePwshCommand() {
	suite.Equal(
		"Remove-DhcpServerv4Failover -Confirm:$false -Name 'test-failover'",
		FailoverV4DeleteParams{Name: "test-failover"}.pwshCommand(),
	)
	suite.Equal(
		"Remove-DhcpServerv4Failover -Confirm:$false -Name 'test-failover' -Force",
		FailoverV4DeleteParams{Name: "test-failover", Force: true}.pwshCommand(),
	)
}

func (suite *DhcpServerUnitTestSuite) TestFailoverV4Delete() {
	suite.Run("should delete the failover", func() {
		ctx := context.Background()
		mockConn := mockConnection.NewMockConnection(suite.T())
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Remove-DhcpServerv4Failover -Confirm:$false -Name 'test'").
			Return(connection.CmdResult{}, nil)
		suite.NoError(NewClient(mockConn).FailoverV4Delete(ctx, FailoverV4DeleteParams{Name: "test"}))
	})

	suite.Run("should return an error with empty parameters", func() {
		c := NewClient(mockConnection.NewMockConnection(suite.T()))
		err := c.FailoverV4Delete(context.Background(), FailoverV4DeleteParams{})
		suite.EqualError(err, "windows.dhcp.FailoverV4Delete: failover parameter 'Name' must be set")
	})
}

// The shape of the address list depends on the number of addresses.
func (suite *DhcpServerUnitTestSuite) TestIpv4ListUnmarshalJSON() {
	one := ipv4List{netip.MustParseAddr("192.168.10.0")}
	for input, expected := range map[string]ipv4List{
		`null`:                 nil,
		`{"Address":698560}`:   one,
		`[{"Address":698560}]`: one,
		`{"value":[{"Address":698560}],"Count":1}`: one,
	} {
		var l ipv4List
		suite.NoError(json.Unmarshal([]byte(input), &l), input)
		suite.Equal(expected, l, input)
	}
}
