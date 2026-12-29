package main

import (
	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/Manticore/network/ldap"
	"github.com/TheManticoreProject/Manticore/windows/credentials"
	"github.com/TheManticoreProject/goopts/parser"
	"github.com/TheManticoreProject/ldapwordlistharvester/core"
)

var (
	// Configuration
	debug bool

	// Authentication
	authDomain   string
	authUsername string
	authPassword string
	authHashes   string

	// LDAP connection settings
	domainController string
	ldapPort         int
	useLdaps         bool
	useKerberos      bool
	outputFile       string
)

func parseArgs() {
	ap := parser.ArgumentsParser{
		Banner: "manticore-ldapwordlistharvester - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.0",
	}
	ap.SetOptShowBannerOnHelp(true)
	ap.SetOptShowBannerOnRun(true)

	// Configuration flags
	configGroup, err := ap.NewArgumentGroup("Configuration")
	if err != nil {
		logger.Warnf("Error creating configuration argument group: %s", err)
	} else {
		configGroup.NewBoolArgument(&debug, "", "--debug", false, "Debug mode.")
		configGroup.NewStringArgument(&outputFile, "-o", "--output", "wordlist.txt", false, "Output file.")
	}
	// LDAP Connection Settings
	ldapGroup, err := ap.NewArgumentGroup("LDAP Connection Settings")
	if err != nil {
		logger.Warnf("Error creating LDAP connection argument group: %s", err)
	} else {
		ldapGroup.NewStringArgument(&domainController, "-dc", "--dc-ip", "", true, "Hostname or IP address of the domain controller.")
		ldapGroup.NewTcpPortArgument(&ldapPort, "-lp", "--ldap-port", 389, false, "LDAP server port. Specify 636 for standard LDAPS.")
		ldapGroup.NewBoolArgument(&useLdaps, "-L", "--use-ldaps", false, "Use certificate-verified LDAPS.")
		ldapGroup.NewBoolArgument(&useKerberos, "-k", "--use-kerberos", false, "Use Kerberos authentication.")
	}
	// Authentication flags
	authGroup, err := ap.NewArgumentGroup("Authentication")
	if err != nil {
		logger.Warnf("Error creating authentication argument group: %s", err)
	} else {
		authGroup.NewStringArgument(&authDomain, "-d", "--domain", "", true, "Active Directory domain to authenticate to.")
		authGroup.NewStringArgument(&authUsername, "-u", "--username", "", true, "User to authenticate as.")
		authGroup.NewStringArgument(&authPassword, "-p", "--password", "", false, "Password to authenticate with.")
		authGroup.NewStringArgument(&authHashes, "-H", "--hashes", "", false, "NT/LM hashes, format is LMhash:NThash.")
	}

	ap.Parse()
}

func main() {
	parseArgs()
	if debug {
		logger.SetLevel(logger.LevelDebug)
	}

	creds, err := credentials.NewCredentials(authDomain, authUsername, authPassword, authHashes)
	if err != nil {
		logger.Errorf("Error creating credentials: %s", err)
		return
	}

	ldapSession, err := ldap.NewSession(domainController, ldapPort, creds, useLdaps, useKerberos)
	if err != nil {
		logger.Errorf("Error creating LDAP session: %s", err)
		return
	}
	defer ldapSession.Close()
	if !useLdaps && !useKerberos && creds.GetPassword() != "" && !creds.CanPassTheHash() {
		ldapSession.SetNTLMSealing()
	}
	success, err := ldapSession.Connect()
	if err != nil {
		logger.Errorf("Error connecting to LDAP: %s", err)
		return
	}
	if !success {
		logger.Error("Could not connect to LDAP.")
		return
	}

	wordlist := core.NewWordlist(outputFile)

	core.ExtractADSites(ldapSession, wordlist)

	core.ExtractNamesOfAllObjects(ldapSession, wordlist)

	core.ExtractDescriptionsOfAllObjects(ldapSession, wordlist)

	core.ExtractServicePrincipalNames(ldapSession, wordlist)

	if err := wordlist.Write(); err != nil {
		logger.Errorf("Error writing wordlist: %s", err)
		return
	}

	logger.Print("Done")
}
