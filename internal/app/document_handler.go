package app

import (
	"errors"

	"github.com/0cv/herdr-mobile-relay/internal/protocol"
	"github.com/0cv/herdr-mobile-relay/internal/transport"
	"github.com/0cv/herdr-mobile-relay/internal/workspace"
)

// handleDocumentFile answers a read-only request for a Markdown file an agent linked to by absolute
// path. Unlike the workspace inspector it is not tied to the agent's folder: it reads from the
// folders named in HERDR_RELAY_DOC_ROOTS, so a document anywhere under them opens.
func (s *Server) handleDocumentFile(client *transport.ClientConn, inbound protocol.Inbound) {
	reply := s.reply(client, inbound.RequestID, inbound.Type, "")
	document, err := workspace.ReadDocument(s.cfg.DocRoots, inbound.Path)
	if err != nil {
		message := "Document could not be opened"
		var public *workspace.Error
		if errors.As(err, &public) {
			message = public.Message
		}
		reply.fail(message)
		return
	}
	reply.complete(document)
}
