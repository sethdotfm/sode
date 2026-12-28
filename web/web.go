// Package web embeds the browser UI.
package web

import "embed"

//go:embed index.html log.html notfound.html panels.html paneleditor.html panelpublic.html panel.html panels-logo.svg sodeicons.svg *.js base.css sodeparts.css bar.css desktop.css mobile.css history.css exportimport.css log.css panels.css panelmon.css paneldirectory.css gridpanel.css gridpanelphone.css gridpopup.css tiepicker.css phonedialogs.css routers.css lock.css touch.css setup.css approvalcards.css palette.css sodecolors.css manual vendor
var FS embed.FS
