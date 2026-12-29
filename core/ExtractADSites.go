package core

import (
	"fmt"
	"strings"

	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/Manticore/network/ldap"
)

// ExtractADSites extracts the AD Sites from the LDAP server.
// It uses the ldap.Session to query the LDAP server and get the AD Sites.
// It then adds the AD Sites to the wordlist.
func ExtractADSites(ldapSession *ldap.Session, wordlist *Wordlist) {
	// Extract AD Sites

	logger.Info("Extracting AD Sites from LDAP...")

	query := "(objectClass=site)"
	ldapResults, err := ldapSession.QueryWholeSubtree("configurationNamingContext", query, []string{"name", "description"})
	if err != nil {
		logger.Error(fmt.Sprintf("Error querying LDAP: %s", err))
		return
	}

	candidates := make([]string, 0)
	for _, entry := range ldapResults {
		for _, description := range entry.GetEqualFoldAttributeValues("description") {
			candidates = append(candidates, strings.Split(description, " ")...)
		}
		for _, name := range entry.GetEqualFoldAttributeValues("name") {
			if name != "" {
				candidates = append(candidates, strings.Split(name, " ")...)
			}
		}
	}

	nwords := wordlist.AddUniqueWords(candidates)

	logger.Info(fmt.Sprintf(" └──[+] Added %d unique words to wordlist.", nwords))
}
