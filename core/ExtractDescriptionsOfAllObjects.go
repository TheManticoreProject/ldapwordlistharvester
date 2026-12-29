package core

import (
	"fmt"

	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/Manticore/network/ldap"
)

// ExtractDescriptionsOfAllObjects extracts the descriptions of all objects from the LDAP server.
// It uses the ldap.Session to query the LDAP server and get the descriptions of all objects.
// It then adds the descriptions to the wordlist.
func ExtractDescriptionsOfAllObjects(ldapSession *ldap.Session, wordlist *Wordlist) {
	logger.Info("Extracting descriptions of all objects from LDAP...")

	query := "(objectClass=*)"
	ldapResults, err := ldapSession.QueryWholeSubtree("", query, []string{"description"})
	if err != nil {
		logger.Error(fmt.Sprintf("Error querying LDAP: %s", err))
		return
	}

	candidates := make([]string, 0)
	for _, entry := range ldapResults {
		candidates = append(candidates, wordsFromAttributeValues(entry.GetEqualFoldAttributeValues("description"))...)
	}

	nwords := wordlist.AddUniqueWords(candidates)

	logger.Info(fmt.Sprintf(" └──[+] Added %d unique words to wordlist.", nwords))
}
