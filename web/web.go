// Package web embeds the browser UI.
package web

import "embed"

// The kit's docs, templates/ and panels/ are for people who write Sode, so they are not embedded.
//
//go:embed index.html log.html notfound.html panels.html paneleditor.html panelpublic.html panel.html panels-logo.svg sodeicons.svg *.js base.css sodeparts.css bar.css desktop.css mobile.css history.css exportimport.css log.css panels.css panelmon.css paneldirectory.css gridpanel.css gridpanelphone.css gridpopup.css tiepicker.css phonedialogs.css routers.css lock.css touch.css setup.css approvalcards.css palette.css sodecolors.css manual vendor/belay-ui/css vendor/belay-ui/fonts vendor/belay-ui/icons vendor/belay-ui/js vendor/belay-ui/LICENSE vendor/belay-ui/NOTICE.md
var FS embed.FS
