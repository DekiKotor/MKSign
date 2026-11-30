# RC2 functional recovery

Historical baseline: verified P1.5 executable SHA256
13ea1b61d23be4b982941dcfabf2ecd1c895c655e3cddd7e220c54c7d7e091f0 used the
P1.4 source correction archive f4b8a5b919fe9333800ee9d58c93d4745bf6b0dd7f7ecf8c7eaa205531a6ea9c.
Its adapter used origin-scoped popup permission and detached form repair.
This release does not import that permissive historical deployment profile.
P1.9 2c9ae09586d87431da70d9fd4f69182c6fc1ebd2 is the retained native shell lineage.

Public Windows evidence: eTax root is a frameset with same-origin empty.jsp,
header.jsp, left_frame.jsp, main.jsp and footer_new.jsp under //includes/.
main.jsp contains window.open; left_frame.jsp contains login POST. Public
e-services login.seam contains a same-path POST form and _self navigation
for forgotPasswordBegin.seam and publicNewsDev.seam. RC1 denied all subframes,
all POSTs and document paths other than the shortcuts, and closed secondary
browser windows. RC2 permits institution-origin JSP/SEAM document paths
and same-origin document/XHR POSTs; uses native window handling with popup
blocking retained, instead of closing secondary windows wholesale. Existing
NSS provisioning, approved CONNECT destinations and disabled Java remain.
Graphical browser rendering, popup continuity and real login are not yet
verified. No credentials were used. Do not authenticate in this candidate.

The public historical Signer.jar URL responded HTTP 200 with Java archive
MIME, 4260694 bytes and SHA256
289f01ea0ab646c685f2a7b3eceb68f112f537553c401bfb0773f4a8dfcd1c9b,
different from the historical cached artifact. It is not verified as the
current authenticated invocation's JAR or trusted for execution.
No Java containment, provider installation or signing changes were applied.
Use the inherited RC1 readiness and metadata tools, but do not apply the
experimental WFP prototype. No host setup or rollback is required.
