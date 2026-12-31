// Entry for /panels, /panels/public, /panels/editor and /panels/<id>.
import { once, connect, S } from './core.js';
import { selfReload } from './leaveguard.js';
import './lock.js';
import './inboxdialog.js';
import { runPanel } from './panelrun.js';
import { runPanelsList } from './panelslist.js';
import { runDirectory } from './paneldirectory.js';
import { panelIdFrom } from './panelrules.js';
import { runEditor } from './paneleditor.js';
import { initFind } from './editorfind.js';
import { initArtTool } from './editorarttool.js';
import { initTemplates } from './editortemplates.js';
import { initSidebar } from './editorside.js';
import { initNameEdit } from './editorname.js';
import { initGrip } from './editorgrip.js';
import { initMultiviewWarnings } from './editormultiview.js';
import { opensItems } from './editoropens.js';
import { orderItems } from './editororder.js';
import { bigScroll, bigScrollAll } from './bigscroll.js';
import { linkInstall, OTHER_INSTALL } from './itemlink.js';
import { layout, onLayout } from './layout.js';
import { desktopOnly } from './desktoponly.js';
import { showApprovalCards } from './approvalcards.js';
import './palette.js';
import './homekey.js';
import './themekey.js';
import './docskey.js';
import { registerShell } from './swreg.js';
import { panelsBar } from './panelsbar.js';

const id = panelIdFrom(location.pathname);

// The run page leaves the grid's scrolling to the grid's own code.
if (!id) bigScrollAll();
else for (const n of document.querySelectorAll('#confirm-body, #keys .bl-modal__body, .sode-panel__offline-box')) bigScroll(n);

// An Item link names its install, so the panel waits for the hello to say which install this is.
function runLinked() {
  if (!linkInstall(location.hash)) return runPanel(id);
  once('helloData', () => {
    if (linkInstall(location.hash) === S.installUid) return runPanel(id);
    const note = document.getElementById('panels-note');
    note.textContent = OTHER_INSTALL;
    note.hidden = false;
  });
}

// No phone editor (docs/panels-design.md, Phone and touch).
function editorOnPhone() {
  const head = document.querySelector('.sode-ed > .sode-panels__head');
  panelsBar(head, { panels: true });
  for (const n of document.querySelectorAll('.sode-ed > *')) if (n !== head) n.hidden = true;
  head.after(desktopOnly('edit panels'));
  onLayout(() => selfReload());
}

if (!id) showApprovalCards();

if (id) runLinked();
else if (document.getElementById('ed-grid') && layout() === 'phone') editorOnPhone();
else if (document.getElementById('ed-grid'))
  runEditor().then((editor) => {
    const find = initFind(editor);
    initArtTool(editor, find);
    initTemplates(editor);
    const grip = initGrip(editor);
    const pick = (id) => {
      find.setOrder(id);
      editor.refresh();
    };
    editor.addMenuSection((g) => opensItems(editor, g));
    editor.addMenuSection((g) => orderItems(g, { order: find.order(), dragged: grip.dragged(), pick }));
    initMultiviewWarnings(editor);
    editor.refresh();
    initNameEdit(initSidebar(editor).renameField);
  });
else if (document.getElementById('public-list')) {
  panelsBar(document.querySelector('.sode-panels__head'), { panels: true, own: false });
  runDirectory();
} else {
  panelsBar(document.querySelector('.sode-panels__head'));
  runPanelsList();
}

registerShell();
connect();
