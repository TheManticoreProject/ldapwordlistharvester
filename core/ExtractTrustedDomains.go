package core

import (
	"fmt"

	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/Manticore/network/ldap"
)

// ExtractTrustedDomains extracts the trusted domains from the LDAP server.
// It uses the ldap.Session to query the LDAP server and get the trusted domains.
// It then adds the trusted domains to the wordlist.
func ExtractTrustedDomains(ldapSession *ldap.Session, wordlist *Wordlist) {
	logger.Info("Extracting trusted domains from LDAP...")

	query := "(objectClass=trustedDomain)"
	ldapResults, err := ldapSession.QueryWholeSubtree("", query, []string{"name", "description"})
	if err != nil {
		logger.Error(fmt.Sprintf("Error querying LDAP: %s", err))
		return
	}

	candidates := make([]string, 0)
	for _, entry := range ldapResults {
		candidates = append(candidates, wordsFromAttributeValues(entry.GetEqualFoldAttributeValues("description"))...)
		candidates = append(candidates, wordsFromAttributeValues(entry.GetEqualFoldAttributeValues("name"))...)
	}

	nwords := wordlist.AddUniqueWords(candidates)

	logger.Info(fmt.Sprintf(" └──[+] Added %d unique words to wordlist.", nwords))
}
