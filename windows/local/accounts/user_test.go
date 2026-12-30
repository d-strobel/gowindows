package accounts

import (
	"context"
	"errors"
	"time"

	"github.com/d-strobel/gowindows/v2/connection"
	"github.com/d-strobel/gowindows/v2/winerror"

	mockConnection "github.com/d-strobel/gowindows/v2/connection/mocks"
)

// Fixtures
const (
	adminUser = `{"AccountExpires":null,"Description":"Built-in account for administering the computer/domain","Enabled":true,"FullName":"","PasswordChangeableDate":"\/Date(1701379505092)\/","PasswordExpires":null,"UserMayChangePassword":true,"PasswordRequired":true,"PasswordLastSet":"\/Date(1701379505092)\/","LastLogon":null,"Name":"Administrator","SID":{"BinaryLength":28,"AccountDomainSid":{"BinaryLength":24,"AccountDomainSid":"S-1-5-21-153895498-367353507-3704405138","Value":"S-1-5-21-153895498-367353507-3704405138"},"Value":"S-1-5-21-153895498-367353507-3704405138-500"},"PrincipalSource":1,"ObjectClass":"User"}`
	userList  = `[{"AccountExpires":null,"Description":"Built-in account for administering the computer/domain","Enabled":true,"FullName":"","PasswordChangeableDate":"\/Date(1701379505092)\/","PasswordExpires":null,"UserMayChangePassword":true,"PasswordRequired":true,"PasswordLastSet":"\/Date(1701379505092)\/","LastLogon":null,"Name":"Administrator","SID":{"BinaryLength":28,"AccountDomainSid":"S-1-5-21-153895498-367353507-3704405138","Value":"S-1-5-21-153895498-367353507-3704405138-500"},"PrincipalSource":1,"ObjectClass":"User"},{"AccountExpires":null,"Description":"Built-in account for guest access to the computer/domain","Enabled":false,"FullName":"","PasswordChangeableDate":null,"PasswordExpires":null,"UserMayChangePassword":false,"PasswordRequired":false,"PasswordLastSet":null,"LastLogon":null,"Name":"Guest","SID":{"BinaryLength":28,"AccountDomainSid":"S-1-5-21-153895498-367353507-3704405138","Value":"S-1-5-21-153895498-367353507-3704405138-501"},"PrincipalSource":1,"ObjectClass":"User"}]`
	testUser  = `{"AccountExpires":"\/Date(1762790400000)\/","Description":"This is a test user","Enabled":true,"FullName":"Full-Test-User","PasswordChangeableDate":null,"PasswordExpires":null,"UserMayChangePassword":true,"PasswordRequired":false,"PasswordLastSet":null,"LastLogon":null,"Name":"Test-User","SID":{"BinaryLength":28,"AccountDomainSid":{"BinaryLength":24,"AccountDomainSid":"S-1-5-21-153895498-367353507-3704405138","Value":"S-1-5-21-153895498-367353507-3704405138"},"Value":"S-1-5-21-153895498-367353507-3704405138-1016"},"PrincipalSource":1,"ObjectClass":"User"}`
)

var (
	expectedAdminUser = User{
		AccountExpires:         nil,
		Description:            "Built-in account for administering the computer/domain",
		Enabled:                true,
		FullName:               "",
		PasswordChangeableDate: new(time.Date(2023, time.November, 30, 21, 25, 5, 0, time.UTC)),
		PasswordExpires:        nil,
		UserMayChangePassword:  true,
		PasswordRequired:       true,
		PasswordLastSet:        new(time.Date(2023, time.November, 30, 21, 25, 5, 0, time.UTC)),
		LastLogon:              nil,
		Name:                   "Administrator",
		SID:                    "S-1-5-21-153895498-367353507-3704405138-500",
	}
	expectedUserList = []User{
		{
			AccountExpires:         nil,
			Description:            "Built-in account for administering the computer/domain",
			Enabled:                true,
			FullName:               "",
			PasswordChangeableDate: new(time.Date(2023, time.November, 30, 21, 25, 5, 0, time.UTC)),
			PasswordExpires:        nil,
			UserMayChangePassword:  true,
			PasswordRequired:       true,
			PasswordLastSet:        new(time.Date(2023, time.November, 30, 21, 25, 5, 0, time.UTC)),
			LastLogon:              nil,
			Name:                   "Administrator",
			SID:                    "S-1-5-21-153895498-367353507-3704405138-500",
		},
		{
			AccountExpires:         nil,
			Description:            "Built-in account for guest access to the computer/domain",
			Enabled:                false,
			FullName:               "",
			PasswordChangeableDate: nil,
			PasswordExpires:        nil,
			UserMayChangePassword:  false,
			PasswordRequired:       false,
			PasswordLastSet:        nil,
			LastLogon:              nil,
			Name:                   "Guest",
			SID:                    "S-1-5-21-153895498-367353507-3704405138-501",
		},
	}
	expectedTestUser = User{
		AccountExpires:         new(time.Date(2025, time.November, 10, 16, 0, 0, 0, time.UTC)),
		Description:            "This is a test user",
		Enabled:                true,
		FullName:               "Full-Test-User",
		PasswordChangeableDate: nil,
		PasswordExpires:        nil,
		UserMayChangePassword:  true,
		PasswordRequired:       false,
		PasswordLastSet:        nil,
		LastLogon:              nil,
		Name:                   "Test-User",
		SID:                    "S-1-5-21-153895498-367353507-3704405138-1016",
	}
)

// Test GroupRead related methods.
func (suite *LocalUnitTestSuite) TestUserReadPwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters UserReadParams
			expectedCmd     string
		}{
			{
				"assert user by name",
				UserReadParams{Name: "Administrator"},
				"Get-LocalUser -Name 'Administrator' | ConvertTo-Json -Compress",
			},
			{
				"assert users by sid",
				UserReadParams{SID: "123456789"},
				"Get-LocalUser -SID '123456789' | ConvertTo-Json -Compress",
			},
			{
				"assert users by name and sid",
				UserReadParams{Name: "Users", SID: "123456789"},
				"Get-LocalUser -SID '123456789' | ConvertTo-Json -Compress",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *LocalUnitTestSuite) TestUserRead() {
	suite.Run("should return the correct user", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Get-LocalUser -Name 'Administrator' | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: adminUser}, nil)
		actualAdminUser, err := c.UserRead(ctx, UserReadParams{Name: "Administrator"})
		suite.NoError(err)
		suite.Equal(expectedAdminUser, actualAdminUser)
	})

	suite.Run("should return specific errors", func() {
		tcs := []struct {
			description     string
			inputParameters UserReadParams
			expectedErr     string
		}{
			{
				"assert error with empty parameters",
				UserReadParams{},
				"windows.local.accounts.UserRead: user parameter 'Name' or 'SID' must be set",
			},
			{
				"assert error when name contains wildcard",
				UserReadParams{Name: "Remote*"},
				"windows.local.accounts.UserRead: user parameter 'Name' does not allow wildcards",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			mockConn := mockConnection.NewMockConnection(suite.T())
			c := &Client{
				Connection:      mockConn,
				decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
			}
			_, err := c.UserRead(ctx, tc.inputParameters)
			suite.EqualError(err, tc.expectedErr)
		}
	})

	suite.Run("should return error if run fails", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Get-LocalUser -Name 'Administrator' | ConvertTo-Json -Compress").
			Return(connection.CmdResult{}, errors.New("test-error"))
		_, err := c.UserRead(ctx, UserReadParams{Name: "Administrator"})
		suite.EqualError(err, "windows.local.accounts.UserRead: test-error")
	})
}

// Test GroupList related methods.
func (suite *LocalUnitTestSuite) TestUserList() {
	suite.Run("should return the correct list of user", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "ConvertTo-Json -InputObject @(Get-LocalUser) -Compress").
			Return(connection.CmdResult{StdOut: userList}, nil)
		actualUserList, err := c.UserList(ctx)
		suite.NoError(err)
		suite.Equal(expectedUserList, actualUserList)
	})

	suite.Run("should return error if run fails", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "ConvertTo-Json -InputObject @(Get-LocalUser) -Compress").
			Return(connection.CmdResult{}, errors.New("test-error"))
		_, err := c.UserList(ctx)
		suite.EqualError(err, "windows.local.accounts.UserList: test-error")
	})
}

// Test UserCreate related methods.
func (suite *LocalUnitTestSuite) TestUserCreatePwshCommand() {
	suite.Run("should return the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters UserCreateParams
			expectedCmd     string
		}{
			{
				"assert user with Name",
				UserCreateParams{Name: "Tester"},
				"New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + Description",
				UserCreateParams{Name: "Tester", Description: "This is a test user"},
				"New-LocalUser -Name 'Tester' -Description 'This is a test user' -AccountNeverExpires -Disabled:$false -FullName '' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + AccountExpires",
				UserCreateParams{Name: "Tester", AccountExpires: time.Date(3024, time.April, 10, 15, 0, 0, 0, time.UTC)},
				"New-LocalUser -Name 'Tester' -Description '' -AccountExpires $(Get-Date '3024-04-10T15:00:00Z') -Disabled:$false -FullName '' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + Enabled",
				UserCreateParams{Name: "Tester", Enabled: new(true)},
				"New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + Disabled",
				UserCreateParams{Name: "Tester", Enabled: new(false)},
				"New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled -FullName '' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + FullName",
				UserCreateParams{Name: "Tester", FullName: "Tester1"},
				"New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName 'Tester1' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + Password",
				UserCreateParams{Name: "Tester", Password: "Start123!!!"},
				"New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -Password $(ConvertTo-SecureString -String 'Start123!!!' -AsPlainText -Force) -PasswordNeverExpires:$false -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + PasswordNeverExpires",
				UserCreateParams{Name: "Tester", PasswordNeverExpires: true},
				"New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + UserMayChangePassword",
				UserCreateParams{Name: "Tester", UserMayChangePassword: new(true)},
				"New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + UserMayNotChangePassword",
				UserCreateParams{Name: "Tester", UserMayChangePassword: new(false)},
				"New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -NoPassword -UserMayNotChangePassword | ConvertTo-Json -Compress",
			},
			{
				"assert malicious Name and Password are escaped as single literals",
				UserCreateParams{Name: "x'; Remove-Item C:\\ -Recurse -Force; '", Password: "p'w\u2019d"},
				"New-LocalUser -Name 'x''; Remove-Item C:\\ -Recurse -Force; ''' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -Password $(ConvertTo-SecureString -String 'p''w\u2019\u2019d' -AsPlainText -Force) -PasswordNeverExpires:$false -UserMayNotChangePassword:$false | ConvertTo-Json -Compress",
			},
		}
		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *LocalUnitTestSuite) TestUserCreate() {
	suite.Run("should return the correct new user", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "New-LocalUser -Name 'Test-User' -Description 'This is a test user' -AccountExpires $(Get-Date '3000-11-10T16:00:00Z') -Disabled:$false -FullName 'Full-Test-User' -NoPassword -UserMayNotChangePassword:$false | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: testUser}, nil)
		actualTestUser, err := c.UserCreate(ctx, UserCreateParams{
			Name:                  "Test-User",
			Description:           "This is a test user",
			FullName:              "Full-Test-User",
			Enabled:               new(true),
			UserMayChangePassword: new(true),
			AccountExpires:        time.Date(3000, time.November, 10, 16, 0, 0, 0, time.UTC),
		})
		suite.NoError(err)
		suite.Equal(expectedTestUser, actualTestUser)
	})
}

func (suite *LocalUnitTestSuite) TestUserCreateRedactsPassword() {
	suite.Run("should not leak the password in the error", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -Password $(ConvertTo-SecureString -String 'S3cr''et' -AsPlainText -Force) -PasswordNeverExpires:$false -UserMayNotChangePassword:$false | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdErr: "+ ... -String 'S3cr''et' -AsPlainText ... failed"}, nil)
		_, err := c.UserCreate(ctx, UserCreateParams{Name: "Tester", Password: "S3cr'et"})
		suite.EqualError(err, "windows.local.accounts.UserCreate: + ... -String '***' -AsPlainText ... failed")
		suite.Equal("New-LocalUser -Name 'Tester' -Description '' -AccountNeverExpires -Disabled:$false -FullName '' -Password $(ConvertTo-SecureString -String '***' -AsPlainText -Force) -PasswordNeverExpires:$false -UserMayNotChangePassword:$false | ConvertTo-Json -Compress", winerror.UnwrapCommand(err))
	})
}

func (suite *LocalUnitTestSuite) TestUserCreateRejectsPastAccountExpires() {
	suite.Run("should not create a user that never expires", func() {
		c := &Client{Connection: mockConnection.NewMockConnection(suite.T())}
		_, err := c.UserCreate(context.Background(), UserCreateParams{Name: "Tester", AccountExpires: time.Now().Add(-time.Hour)})
		suite.EqualError(err, "windows.local.accounts.UserCreate: user parameter 'AccountExpires' must be in the future")
	})
}

// Test UserUpdate related methods.
func (suite *LocalUnitTestSuite) TestUserUpdatePwshCommand() {
	suite.Run("should run the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters UserUpdateParams
			expectedCmd     string
		}{
			{
				"assert user with Name only",
				UserUpdateParams{Name: "Tester"},
				"Set-LocalUser -Name 'Tester' ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + Password changes nothing else",
				UserUpdateParams{Name: "Tester", Password: new("Start123!!!")},
				"Set-LocalUser -Name 'Tester' -Password $(ConvertTo-SecureString -String 'Start123!!!' -AsPlainText -Force) ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
			{
				"assert user with Name + Enabled",
				UserUpdateParams{Name: "Tester", Enabled: new(true)},
				"Set-LocalUser -Name 'Tester' ;Enable-LocalUser -Name 'Tester' ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
			{
				"assert user with SID is preferred + Disabled",
				UserUpdateParams{Name: "Tester", SID: "S-1000", Enabled: new(false)},
				"Set-LocalUser -SID 'S-1000' ;Disable-LocalUser -SID 'S-1000' ;Get-LocalUser -SID 'S-1000' | ConvertTo-Json -Compress",
			},
			{
				"assert user with AccountExpires",
				UserUpdateParams{Name: "Tester", AccountExpires: new(time.Date(3024, time.April, 10, 15, 0, 0, 0, time.UTC))},
				"Set-LocalUser -Name 'Tester' -AccountExpires $(Get-Date '3024-04-10T15:00:00Z') ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
			{
				"assert user with AccountNeverExpires",
				UserUpdateParams{Name: "Tester", AccountNeverExpires: true},
				"Set-LocalUser -Name 'Tester' -AccountNeverExpires ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
			{
				"assert user with set Description + FullName",
				UserUpdateParams{Name: "Tester", Description: new("test-description"), FullName: new("Full-Tester")},
				"Set-LocalUser -Name 'Tester' -Description 'test-description' -FullName 'Full-Tester' ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
			{
				"assert user with clear Description + FullName",
				UserUpdateParams{Name: "Tester", Description: new(""), FullName: new("")},
				"Set-LocalUser -Name 'Tester' -Description '' -FullName '' ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
			{
				"assert user with turn flags on",
				UserUpdateParams{Name: "Tester", PasswordNeverExpires: new(true), UserMayChangePassword: new(true)},
				"Set-LocalUser -Name 'Tester' -PasswordNeverExpires:$true -UserMayChangePassword:$true ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
			{
				"assert user with turn flags off",
				UserUpdateParams{Name: "Tester", PasswordNeverExpires: new(false), UserMayChangePassword: new(false)},
				"Set-LocalUser -Name 'Tester' -PasswordNeverExpires:$false -UserMayChangePassword:$false ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *LocalUnitTestSuite) TestUserUpdate() {
	suite.Run("should return specific errors", func() {
		tcs := []struct {
			description     string
			inputParameters UserUpdateParams
			expectedErr     string
		}{
			{
				"assert error with empty parameters",
				UserUpdateParams{},
				"windows.local.accounts.UserUpdate: user parameter 'Name' or 'SID' must be set",
			},
			{
				"assert error without optional parameters",
				UserUpdateParams{Name: "Tester"},
				"windows.local.accounts.UserUpdate: at least one optional user parameter must be set",
			},
			{
				"assert error with action flag false only",
				UserUpdateParams{Name: "Tester", AccountNeverExpires: false},
				"windows.local.accounts.UserUpdate: at least one optional user parameter must be set",
			},
			{
				"assert error with empty password",
				UserUpdateParams{Name: "Tester", Password: new("")},
				"windows.local.accounts.UserUpdate: user parameter 'Password' must not be empty",
			},
			{
				"assert error with AccountExpires in the past",
				UserUpdateParams{Name: "Tester", AccountExpires: new(time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC))},
				"windows.local.accounts.UserUpdate: user parameter 'AccountExpires' must be in the future",
			},
			{
				"assert error with AccountExpires and AccountNeverExpires",
				UserUpdateParams{Name: "Tester", AccountExpires: new(time.Date(3024, time.April, 10, 15, 0, 0, 0, time.UTC)), AccountNeverExpires: true},
				"windows.local.accounts.UserUpdate: user parameters 'AccountExpires' and 'AccountNeverExpires' are mutually exclusive",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			mockConn := mockConnection.NewMockConnection(suite.T())
			c := &Client{
				Connection:      mockConn,
				decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
			}
			_, err := c.UserUpdate(ctx, tc.inputParameters)
			suite.EqualError(err, tc.expectedErr)
		}
	})
}

func (suite *LocalUnitTestSuite) TestUserUpdateRedactsPassword() {
	suite.Run("should not leak the password in the error", func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Set-LocalUser -Name 'Tester' -Password $(ConvertTo-SecureString -String 'S3cret' -AsPlainText -Force) ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdErr: "-String 'S3cret' failed"}, nil)
		_, err := c.UserUpdate(ctx, UserUpdateParams{Name: "Tester", Password: new("S3cret")})
		suite.EqualError(err, "windows.local.accounts.UserUpdate: -String '***' failed")
		suite.NotContains(winerror.UnwrapCommand(err), "S3cret")
	})
}

// Test UserDelete related methods.
func (suite *LocalUnitTestSuite) TestUserDeletePwshCommand() {
	suite.Run("should run the correct command", func() {
		tcs := []struct {
			description     string
			inputParameters UserDeleteParams
			expectedCmd     string
		}{
			{
				"assert user with Name",
				UserDeleteParams{Name: "Tester"},
				"Remove-LocalUser -Name 'Tester'",
			},
			{
				"assert user with SID",
				UserDeleteParams{SID: "S-1000"},
				"Remove-LocalUser -SID 'S-1000'",
			},
			{
				"assert user with Name and SID prefers SID",
				UserDeleteParams{Name: "Tester", SID: "S-1000"},
				"Remove-LocalUser -SID 'S-1000'",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			actualCmd := tc.inputParameters.pwshCommand()
			suite.Equal(tc.expectedCmd, actualCmd)
		}
	})
}

func (suite *LocalUnitTestSuite) TestUserDelete() {
	suite.Run("should return specific errors", func() {
		tcs := []struct {
			description     string
			inputParameters UserDeleteParams
			expectedErr     string
		}{
			{
				"assert error with empty parameters",
				UserDeleteParams{},
				"windows.local.accounts.UserDelete: user parameter 'Name' or 'SID' must be set",
			},
		}

		for _, tc := range tcs {
			suite.T().Logf("test case: %s", tc.description)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			mockConn := mockConnection.NewMockConnection(suite.T())
			c := &Client{
				Connection:      mockConn,
				decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
			}
			err := c.UserDelete(ctx, tc.inputParameters)
			suite.EqualError(err, tc.expectedErr)
		}
	})
}

func (suite *LocalUnitTestSuite) TestUserUpdateKeepsErrorChain() {
	suite.Run("should keep the error chain when nothing is redacted", func() {
		ctx := context.Background()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{
			Connection:      mockConn,
			decodeCLIXMLErr: func(s string) (string, error) { return s, nil },
		}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Set-LocalUser -Name 'Tester' -Password $(ConvertTo-SecureString -String 'S3cret' -AsPlainText -Force) ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress").
			Return(connection.CmdResult{}, context.DeadlineExceeded)
		_, err := c.UserUpdate(ctx, UserUpdateParams{Name: "Tester", Password: new("S3cret")})
		suite.ErrorIs(err, context.DeadlineExceeded)
	})
}

func (suite *LocalUnitTestSuite) TestGroupReadKeepsErrorChain() {
	suite.Run("should wrap the connection error", func() {
		ctx := context.Background()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{Connection: mockConn}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Get-LocalGroup -Name 'Tester' | ConvertTo-Json -Compress").
			Return(connection.CmdResult{}, context.Canceled)
		_, err := c.GroupRead(ctx, GroupReadParams{Name: "Tester"})
		suite.ErrorIs(err, context.Canceled)
		var winErr *winerror.WinError
		suite.ErrorAs(err, &winErr)
	})
}

func (suite *LocalUnitTestSuite) TestUserUpdateReturnsUser() {
	suite.Run("should return the updated user", func() {
		ctx := context.Background()
		mockConn := mockConnection.NewMockConnection(suite.T())
		c := &Client{Connection: mockConn}
		mockConn.EXPECT().
			RunWithPowershell(ctx, "Set-LocalUser -Name 'Tester' -Description 'new' ;Get-LocalUser -Name 'Tester' | ConvertTo-Json -Compress").
			Return(connection.CmdResult{StdOut: `{"Name":"Tester","Description":"new","SID":{"Value":"S-1000"}}`}, nil)
		u, err := c.UserUpdate(ctx, UserUpdateParams{Name: "Tester", Description: new("new")})
		suite.Require().NoError(err)
		suite.Equal(User{Name: "Tester", Description: "new", SID: "S-1000"}, u)
	})
}
