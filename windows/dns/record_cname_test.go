package dns

import (
	"context"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	mockConnection "github.com/d-strobel/gowindows/v2/connection/mocks"
	"github.com/d-strobel/gowindows/v2/internal/parsing"
	"github.com/d-strobel/gowindows/v2/winerror"
)

// Fixtures
const (
	recordCNAMEJson = `{"DistinguishedName":"DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local","Hostname":"test","RecordType":"CName","Timestamp":null,"timetolive":{"Ticks":36000000000,"Days":0,"Hours":1,"Milliseconds":0,"Minutes":0,"Seconds":0,"TotalDays":0.041666666666666664,"TotalHours":1,"TotalMilliseconds":3600000,"TotalMinutes":60,"TotalSeconds":3600},"RecordData":{"CimClass":"root/Microsoft/Windows/DNS:DnsServerResourceRecordCName","CimInstanceProperties":["HostNameAlias = \"testalias\""],"CimSystemProperties":"Microsoft.Management.Infrastructure.CimSystemProperties"},"Type":1}`

	// recordCNAMEExistsErr = `Fehler beim Erstellen des Ressourcendatensatzes "terratest" in der Zone "test.local" auf dem Server "DC-01".In Zeile:1 Zeichen:43
	//        ... yContinue'; Add-DnsServerResourceRecordCName -AllowUpdateAny:$false -Crea ...
	//                        ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
	//        CategoryInfo          : ResourceExists: (terratest:root/Microsoft/...ResourceRecordCName) [Add-DnsServerResourceReco rdA], CimException
	//        FullyQualifiedErrorId : WIN32 9711,Add-DnsServerResourceRecordCName)
	// `
)

var (
	expectedRecordCNAME = RecordCNAME{
		DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
		Name:              "test",
		Timestamp:         time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		TimeToLive:        time.Second * 3600,
		CNAME:             "testalias",
	}
)

// Test the convertOutput method.
func (suite *DnsServerUnitTestSuite) TestRecordCNAMEConvertOutput() {
	suite.Run("should return the correct object", func() {
		tcs := []struct {
			description            string
			expectedRecordCNAME    RecordCNAME
			inputRecordCNAMEObject recordObject
		}{
			{
				"should return the correct RecordCNAME object",
				RecordCNAME{
					Name:              "test",
					DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
					Timestamp:         time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
					TimeToLive:        time.Second * 3600,
					CNAME:             "testalias",
				},
				recordObject{
					DistinguishedName: "DC=test,DC=test.local,cn=MicrosoftDNS,DC=DomainDnsZones,DC=test,DC=local",
					Name:              "test",
					RecordType:        "CName",
					Timestamp:         parsing.DotnetTime{},
					TimeToLive:        parsing.CimTimeDuration{Duration: time.Second * 3600},
					RecordData: recordRecordData{
						CimInstanceProperties: parsing.CimClassKeyVal{
							"HostNameAlias": "testalias",
						},
					},
				},
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			r := RecordCNAME{}
			r.convertOutput(tc.inputRecordCNAMEObject)
			suite.Equal(tc.expectedRecordCNAME, r)
		}
	})
}

// Test RecordCNAMERead related methods.
func (suite *DnsServerUnitTestSuite) TestRecordCNAMEReadPwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters RecordCNAMEReadParams
			expectedCmd     string
		}{
			{
				"assert correct command A-Record read by name and zone",
				RecordCNAMEReadParams{Name: "test", Zone: "test.local"},
				"Get-DnsServerResourceRecord -RRType 'CName' -Node -Name 'test' -ZoneName 'test.local' | ConvertTo-Json -Compress",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordCNAMERead() {
	suite.Run("should return the correct CName-Record", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return "", nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Get-DnsServerResourceRecord -RRType 'CName' -Node -Name 'test' -ZoneName 'test.local' | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: recordCNAMEJson}, nil)
		actualRecordCNAME, err := c.RecordCNAMERead(ctx, RecordCNAMEReadParams{Name: "test", Zone: "test.local"})
		suite.NoError(err)
		suite.Equal(expectedRecordCNAME, actualRecordCNAME)
	})
}

// Test RecordCNAMECreate related methods.
func (suite *DnsServerUnitTestSuite) TestRecordCNAMECreatePwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters RecordCNAMECreateParams
			expectedCmd     string
		}{
			{
				"assert with default ttl parameter",
				RecordCNAMECreateParams{Name: "test", Zone: "test.local", CNAME: "testalias"},
				"Add-DnsServerResourceRecordCName -AllowUpdateAny:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -HostNameAlias 'testalias' -TimeToLive $(New-TimeSpan -Seconds 86400) | ConvertTo-Json -Compress",
			},
			{
				"assert with ttl parameter",
				RecordCNAMECreateParams{Name: "test", Zone: "test.local", TimeToLive: time.Second * 3600, CNAME: "testalias"},
				"Add-DnsServerResourceRecordCName -AllowUpdateAny:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -HostNameAlias 'testalias' -TimeToLive $(New-TimeSpan -Seconds 3600) | ConvertTo-Json -Compress",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordCNAMECreate() {

	suite.Run("should return the correct record", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Add-DnsServerResourceRecordCName -AllowUpdateAny:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -HostNameAlias 'testalias' -TimeToLive $(New-TimeSpan -Seconds 3600) | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: recordCNAMEJson}, nil)
		actualRecord, err := c.RecordCNAMECreate(ctx, RecordCNAMECreateParams{Name: "test", Zone: "test.local", CNAME: "testalias", TimeToLive: time.Second * 3600})
		suite.NoError(err)
		suite.Equal(expectedRecordCNAME, actualRecord)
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
			RunWithPowershell(ctx, "Add-DnsServerResourceRecordCName -AllowUpdateAny:$false -AgeRecord:$false -Confirm:$false -PassThru -Name 'test' -ZoneName 'test.local' -HostNameAlias 'testalias' -TimeToLive $(New-TimeSpan -Seconds 3600) | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdErr: recordExistsErr}, nil)

		_, err := c.RecordCNAMECreate(ctx, RecordCNAMECreateParams{Name: "test", Zone: "test.local", CNAME: "testalias", TimeToLive: time.Second * 3600})
		suite.ErrorIs(err, winerror.ErrAlreadyExists)
	})
}

// Test RecordCNAMEUpdate related methods.
func (suite *DnsServerUnitTestSuite) TestRecordCNAMEUpdatePwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters RecordCNAMEUpdateParams
			expectedCmd     string
		}{
			{
				"assert without ttl parameter",
				RecordCNAMEUpdateParams{Name: "test", Zone: "test.local", TimeToLive: time.Second * 3600, CNAME: "testalias"},
				"$r=Get-DnsServerResourceRecord -RRType 'CName' -Node -Name 'test' -ZoneName 'test.local' ;$n=[ciminstance]::new($r) ;$n.TimeToLive=New-TimeSpan -Seconds 3600 ;$n.RecordData.HostNameAlias='testalias' ;Set-DnsServerResourceRecord -OldInputObject $r -NewInputObject $n -ZoneName 'test.local' -PassThru | ConvertTo-Json -Compress",
			},
			{
				"assert that the TTL is kept if not set",
				RecordCNAMEUpdateParams{Name: "test", Zone: "test.local", CNAME: "testalias"},
				"$r=Get-DnsServerResourceRecord -RRType 'CName' -Node -Name 'test' -ZoneName 'test.local' ;$n=[ciminstance]::new($r) ;$n.RecordData.HostNameAlias='testalias' ;Set-DnsServerResourceRecord -OldInputObject $r -NewInputObject $n -ZoneName 'test.local' -PassThru | ConvertTo-Json -Compress",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordCNAMEUpdate() {
	suite.Run("should return the correct updated record", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "$r=Get-DnsServerResourceRecord -RRType 'CName' -Node -Name 'test' -ZoneName 'test.local' ;$n=[ciminstance]::new($r) ;$n.TimeToLive=New-TimeSpan -Seconds 3600 ;$n.RecordData.HostNameAlias='testalias' ;Set-DnsServerResourceRecord -OldInputObject $r -NewInputObject $n -ZoneName 'test.local' -PassThru | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: recordCNAMEJson}, nil)
		actualRecord, err := c.RecordCNAMEUpdate(ctx, RecordCNAMEUpdateParams{Name: "test", Zone: "test.local", CNAME: "testalias", TimeToLive: time.Second * 3600})
		suite.NoError(err)
		suite.Equal(expectedRecordCNAME, actualRecord)
	})
}

// Test RecordCNAMEDelete related methods.
func (suite *DnsServerUnitTestSuite) TestRecordCNAMEDeletePwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters RecordCNAMEDeleteParams
			expectedCmd     string
		}{
			{
				"assert with name and zone",
				RecordCNAMEDeleteParams{Name: "test", Zone: "test.local"},
				"Remove-DnsServerResourceRecord -RRType 'CName' -Force -Name 'test' -ZoneName 'test.local'",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *DnsServerUnitTestSuite) TestRecordCNAMEDelete() {
	suite.Run("should return no error after deletion", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Remove-DnsServerResourceRecord -RRType 'CName' -Force -Name 'test' -ZoneName 'test.local'").
			Return(connection.CmdResult{}, nil)
		err := c.RecordCNAMEDelete(ctx, RecordCNAMEDeleteParams{Name: "test", Zone: "test.local"})
		suite.NoError(err)
	})
}
