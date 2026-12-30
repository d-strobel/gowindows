package dns

import (
	"context"
	"net/netip"
	"strings"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	mockConnection "github.com/d-strobel/gowindows/v2/connection/mocks"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// Fixtures
const (
	recordAJson = `[{"DistinguishedName":"DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local","Hostname":"test","RecordType":"A","Timestamp":null,"timetolive":{"Ticks":36000000000,"Days":0,"Hours":1,"Milliseconds":0,"Minutes":0,"Seconds":0,"TotalDays":0.041666666666666664,"TotalHours":1,"TotalMilliseconds":3600000,"TotalMinutes":60,"TotalSeconds":3600},"RecordData":{"CimClass":"root/Microsoft/Windows/DNS:DnsServerResourceRecordA","CimInstanceProperties":"IPv4Address = \"2.2.2.2\"","CimSystemProperties":"Microsoft.Management.Infrastructure.CimSystemProperties"},"Type":1}]`

	recordExistsErr = `Fehler beim Erstellen des Ressourcendatensatzes "terratest" in der Zone "test.local" auf dem Server "DC-01".In Zeile:1 Zeichen:43
        ... yContinue'; Add-DnsServerResourceRecordA -AllowUpdateAny:$false -Crea ...
                        ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
        CategoryInfo          : ResourceExists: (terratest:root/Microsoft/...ResourceRecordA) [Add-DnsServerResourceReco rdA], CimException
        FullyQualifiedErrorId : WIN32 9711,Add-DnsServerResourceRecordA)
	`
)

var (
	expectedRecordA = RecordA{
		DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
		Name:              "test",
		Timestamp:         nil,
		TimeToLive:        time.Second * 3600,
		Addresses:         []netip.Addr{netip.MustParseAddr("2.2.2.2")},
	}
)

// Test the convertOutput method.
func (suite *DnsServerUnitTestSuite) TestRecordAConvertOutput() {
	suite.Run("should return the correct command", func() {
		timestamp := time.Date(2023, time.November, 30, 21, 25, 5, 0, time.UTC)
		tcs := []struct {
			description        string
			expectedRecordA    RecordA
			inputRecordAObject []recordObject
		}{
			{
				"should preserve a timestamp that is set",
				RecordA{
					Name:              "test",
					DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
					Timestamp:         &timestamp,
					TimeToLive:        time.Duration(time.Second * 3600),
					Addresses:         []netip.Addr{netip.MustParseAddr("2.2.2.2")},
				},
				[]recordObject{
					{
						DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
						Name:              "test",
						RecordType:        "A",
						Timestamp:         parsing.DotnetTime{Time: timestamp, Valid: true},
						TimeToLive:        parsing.CimTimeDuration{Duration: time.Second * 3600},
						RecordData: recordRecordData{
							CimInstanceProperties: parsing.CimClassKeyVal{
								"IPv4Address": "2.2.2.2",
							},
						},
					},
				},
			},
			{
				"should return the correct RecordA object",
				RecordA{
					Name:              "test",
					DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
					Timestamp:         nil,
					TimeToLive:        time.Duration(time.Second * 3600),
					Addresses:         []netip.Addr{netip.MustParseAddr("2.2.2.2")},
				},
				[]recordObject{
					{
						DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
						Name:              "test",
						RecordType:        "A",
						Timestamp:         parsing.DotnetTime{},
						TimeToLive:        parsing.CimTimeDuration{Duration: time.Second * 3600},
						RecordData: recordRecordData{
							CimInstanceProperties: parsing.CimClassKeyVal{
								"IPv4Address": "2.2.2.2",
							},
						},
					},
				},
			},
			{
				"should return the correct RecordA object with multiple addresses and the lowest TTL",
				RecordA{
					Name:              "test",
					DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
					Timestamp:         nil,
					TimeToLive:        time.Duration(time.Second * 60),
					Addresses:         []netip.Addr{netip.MustParseAddr("2.2.2.2"), netip.MustParseAddr("3.3.3.3")},
				},
				[]recordObject{
					{
						DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
						Name:              "test",
						RecordType:        "A",
						Timestamp:         parsing.DotnetTime{},
						TimeToLive:        parsing.CimTimeDuration{Duration: time.Second * 3600},
						RecordData: recordRecordData{
							CimInstanceProperties: parsing.CimClassKeyVal{
								"IPv4Address": "2.2.2.2",
							},
						},
					},
					{
						DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
						Name:              "test",
						RecordType:        "A",
						Timestamp:         parsing.DotnetTime{},
						TimeToLive:        parsing.CimTimeDuration{Duration: time.Second * 60},
						RecordData: recordRecordData{
							CimInstanceProperties: parsing.CimClassKeyVal{
								"IPv4Address": "3.3.3.3",
							},
						},
					},
				},
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			r := RecordA{}
			err := r.convertOutput(tc.inputRecordAObject)
			suite.NoError(err)
			suite.Equal(tc.expectedRecordA, r)
		}
	})
}

// Test RecordARead related methods.
func (suite *DnsServerUnitTestSuite) TestRecordAReadPwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters RecordAReadParams
			expectedCmd     string
		}{
			{
				"assert correct command A-Record read by name and zone",
				RecordAReadParams{Name: "test", Zone: "test.local"},
				"$r=Get-DnsServerResourceRecord -RRType 'A' -Node -Name 'test' -ZoneName 'test.local' ;ConvertTo-Json -InputObject @($r) -Compress",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordARead() {
	suite.Run("should return the correct A-Record", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "$r=Get-DnsServerResourceRecord -RRType 'A' -Node -Name 'test' -ZoneName 'test.local' ;ConvertTo-Json -InputObject @($r) -Compress").
			Return(connection.CmdResult{StdOut: recordAJson}, nil)
		actualRecordA, err := c.RecordARead(ctx, RecordAReadParams{Name: "test", Zone: "test.local"})
		suite.NoError(err)
		suite.Equal(expectedRecordA, actualRecordA)
	})

	suite.Run("should return specific errors", func() {
		tcs := []struct {
			description     string
			inputParameters RecordAReadParams
			expectedErr     string
		}{
			{
				"assert error with empty parameters",
				RecordAReadParams{},
				"windows.dns.RecordARead: record parameters 'Name' and 'Zone' must be set",
			},
			{
				"assert error with Name only parameters",
				RecordAReadParams{Name: "tester"},
				"windows.dns.RecordARead: record parameters 'Name' and 'Zone' must be set",
			},
			{
				"assert error with Zone only parameters",
				RecordAReadParams{Zone: "test.local"},
				"windows.dns.RecordARead: record parameters 'Name' and 'Zone' must be set",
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
			_, err := c.RecordARead(ctx, tc.inputParameters)
			suite.EqualError(err, tc.expectedErr)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordAReadConvertError() {
	suite.Run("should return a WinError with the command on invalid output", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		cmd := "$r=Get-DnsServerResourceRecord -RRType 'A' -Node -Name 'test' -ZoneName 'test.local' ;ConvertTo-Json -InputObject @($r) -Compress"
		mockConn.EXPECT().
			RunWithPowershell(ctx, cmd).
			Return(connection.CmdResult{StdOut: strings.Replace(recordAJson, "2.2.2.2", "invalid", 1)}, nil)
		_, err := c.RecordARead(ctx, RecordAReadParams{Name: "test", Zone: "test.local"})
		suite.ErrorContains(err, "windows.dns.RecordARead: failed to convert output to RecordA object:")
		suite.Equal(cmd, winerror.UnwrapCommand(err))
	})
}

// Test RecordACreate related methods.
func (suite *DnsServerUnitTestSuite) TestRecordACreatePwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters RecordACreateParams
			expectedCmd     string
		}{
			{
				"assert without ttl parameter",
				RecordACreateParams{Name: "test", Zone: "test.local", Addresses: []netip.Addr{netip.MustParseAddr("1.1.1.1")}},
				"$r=Add-DnsServerResourceRecordA -AllowUpdateAny:$false -CreatePtr:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -TimeToLive $(New-TimeSpan -Seconds 86400) -IPv4Address @('1.1.1.1') ;ConvertTo-Json -InputObject @($r) -Compress",
			},
			{
				"assert with multiple ip addresses",
				RecordACreateParams{Name: "test", Zone: "test.local", Addresses: []netip.Addr{netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("2.2.2.2"), netip.MustParseAddr("3.3.3.3")}},
				"$r=Add-DnsServerResourceRecordA -AllowUpdateAny:$false -CreatePtr:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -TimeToLive $(New-TimeSpan -Seconds 86400) -IPv4Address @('1.1.1.1','2.2.2.2','3.3.3.3') ;ConvertTo-Json -InputObject @($r) -Compress",
			},
			{
				"assert with ttl parameter",
				RecordACreateParams{Name: "test", Zone: "test.local", Addresses: []netip.Addr{netip.MustParseAddr("1.1.1.1")}, TimeToLive: time.Second * 3600},
				"$r=Add-DnsServerResourceRecordA -AllowUpdateAny:$false -CreatePtr:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -TimeToLive $(New-TimeSpan -Seconds 3600) -IPv4Address @('1.1.1.1') ;ConvertTo-Json -InputObject @($r) -Compress",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordACreate() {

	suite.Run("should return the correct record", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "$r=Add-DnsServerResourceRecordA -AllowUpdateAny:$false -CreatePtr:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -TimeToLive $(New-TimeSpan -Seconds 3600) -IPv4Address @('1.1.1.1') ;ConvertTo-Json -InputObject @($r) -Compress").
			Return(connection.CmdResult{StdOut: recordAJson}, nil)
		actualRecord, err := c.RecordACreate(ctx, RecordACreateParams{Name: "test", Zone: "test.local", Addresses: []netip.Addr{netip.MustParseAddr("1.1.1.1")}, TimeToLive: time.Second * 3600})
		suite.NoError(err)
		suite.Equal(expectedRecordA, actualRecord)
	})

	suite.Run("should return 'record already exists' error", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "$r=Add-DnsServerResourceRecordA -AllowUpdateAny:$false -CreatePtr:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -TimeToLive $(New-TimeSpan -Seconds 3600) -IPv4Address @('1.1.1.1') ;ConvertTo-Json -InputObject @($r) -Compress").
			Return(connection.CmdResult{StdErr: recordExistsErr}, nil)

		_, err := c.RecordACreate(ctx, RecordACreateParams{Name: "test", Zone: "test.local", Addresses: []netip.Addr{netip.MustParseAddr("1.1.1.1")}, TimeToLive: time.Second * 3600})
		suite.ErrorIs(err, winerror.ErrAlreadyExists)
	})

	suite.Run("should return 'invalid Ipv4' error", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		_, err := c.RecordACreate(ctx, RecordACreateParams{Name: "test", Zone: "test.local", Addresses: []netip.Addr{netip.MustParseAddr("fe80:0010::")}, TimeToLive: time.Second * 3600})
		suite.EqualError(err, "windows.dns.RecordACreate: record parameter 'Addresses' must be a list of IPv4 addresses")
	})
}

// Test RecordAUpdate related methods.
func (suite *DnsServerUnitTestSuite) TestRecordAUpdatePwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters RecordAUpdateParams
			expectedCmd     string
		}{
			{
				"assert without ttl parameter",
				RecordAUpdateParams{Name: "test", Zone: "test.local", TimeToLive: new(time.Second * 3600)},
				"$nr=@();Get-DnsServerResourceRecord -RRType 'A' -Node -Name 'test' -ZoneName 'test.local' | ForEach-Object{$r=$_;$n=[ciminstance]::new($r);$n.TimeToLive=New-TimeSpan -Seconds 3600 ;$nr+=Set-DnsServerResourceRecord -OldInputObject $r -NewInputObject $n -ZoneName 'test.local' -PassThru} ;ConvertTo-Json -InputObject @($nr) -Compress",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordAUpdate() {

	suite.Run("should return the correct record", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "$nr=@();Get-DnsServerResourceRecord -RRType 'A' -Node -Name 'test' -ZoneName 'test.local' | ForEach-Object{$r=$_;$n=[ciminstance]::new($r);$n.TimeToLive=New-TimeSpan -Seconds 3600 ;$nr+=Set-DnsServerResourceRecord -OldInputObject $r -NewInputObject $n -ZoneName 'test.local' -PassThru} ;ConvertTo-Json -InputObject @($nr) -Compress").
			Return(connection.CmdResult{StdOut: recordAJson}, nil)
		actualRecord, err := c.RecordAUpdate(ctx, RecordAUpdateParams{Name: "test", Zone: "test.local", TimeToLive: new(time.Second * 3600)})
		suite.NoError(err)
		suite.Equal(expectedRecordA, actualRecord)
	})
}

// Test RecordADelete related methods.
func (suite *DnsServerUnitTestSuite) TestRecordADeletePwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters RecordADeleteParams
			expectedCmd     string
		}{
			{
				"assert with name and zone",
				RecordADeleteParams{Name: "test", Zone: "test.local"},
				"Remove-DnsServerResourceRecord -RRType 'A' -Force -Name 'test' -ZoneName 'test.local'",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordADelete() {
	suite.Run("should return the correct record", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Remove-DnsServerResourceRecord -RRType 'A' -Force -Name 'test' -ZoneName 'test.local'").
			Return(connection.CmdResult{StdOut: recordAJson}, nil)
		err := c.RecordADelete(ctx, RecordADeleteParams{Name: "test", Zone: "test.local"})
		suite.NoError(err)
	})
}

// Test the convertOutput method with an empty output.
func (suite *DnsServerUnitTestSuite) TestRecordAConvertOutputEmpty() {
	r := RecordA{}
	suite.Error(r.convertOutput(nil))
	suite.Error(r.convertOutput([]recordObject{}))
}
