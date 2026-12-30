# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

IDCloudHost managed Object Storage is the selected service; endpoint/SDK/bucket configuration and guarantees remain unverified. See the [provider decision](README.md#intended-storage-provider). The [four follow-up findings](README.md#open-follow-up-audit) remain open.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies follow-up finding 1's control, not a verified S3 mechanism. Qualification is pending. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation/database tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation/database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; S3 qualification/runtime tests are pending. Absence alone never proves multipart cleanup complete.

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `def37d8dd4760bc5c4cc17de0e73d5cc25e23a79d77dd11ee49389a28607bde9`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 54 | 10 | 27 |
| B | 16 | 5 | 13 |
| C | 23 | 6 | 12 |
| D | 30 | 6 | 21 |
| E | 70 | 9 | 47 |
| F | 12 | 3 | 10 |
| G | 34 | 11 | 28 |
| H | 37 | 2 | 36 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 69 | 11 | 57 |
| L | 38 | 9 | 26 |

Total: **771 source statements represented**, **771 checked**, **0 omitted**. Flowchart: **389 nodes**, **498 edges**. **81 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain.

Verify with `node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check`.

## Compact node source map

These identifiers are rendering details and may change after regeneration. Line numbers refer to VIDEO_UPLOAD_LIFECYCLE.md; several source actions can share one ordered node.

| Chart node | Source lines or purpose |
| --- | --- |
| a | L787 |
| b | L578, L594 |
| c | L652, L699 |
| d | L305, L308, L334, L343, L363, L375, L381, L407, L415 |
| e | L595, L596 |
| f | L419 |
| g | L421, L448 |
| h | L462, L465, L467, L470, L472, L474, L481, L607 |
| i | L137, L174 |
| j | L269 |
| k | L298, L300, L302, L304, L306, L309, L417 |
| l | L581, L583, L585, L587, L589, L591, L593 |
| m | L156, L170 |
| n | L486, L496 |
| o | L705, L789 |
| p | L791 |
| q | L796, L808 |
| r | L815, L831 |
| s | L837, L860 |
| t | Synthetic control, trigger, or scope node |
| u | L57, L60, L63, L66, L131 |
| v | L103, L106, L109, L123, L128 |
| w | L135 |
| x | L145, L147, L149, L151, L173 |
| y | L224 |
| z | L233, L258, L261, L264, L267 |
| aa | L276, L286 |
| ab | L289 |
| ac | L428, L438, L441, L444, L447 |
| ad | L543, L550 |
| ae | L559, L561, L563, L565, L567 |
| af | L633, L635, L637, L639, L643 |
| ag | L717, L729, L731, L783, L786 |
| ah | L79, L83, L87, L130 |
| ai | L82, L122 |
| aj | L92, L95, L99, L129 |
| ak | L159, L162, L166, L169 |
| al | L200, L203 |
| am | L213, L216 |
| an | L240, L244, L248, L253 |
| ao | L313, L336, L412, L416 |
| ap | L315, L327, L332, L335 |
| aq | L321, L352, L394 |
| ar | L325, L354, L398 |
| as | L337, L340 |
| at | L341, L344, L365, L411 |
| au | L347, L356, L361, L364 |
| av | L388, L400, L405, L408 |
| aw | L488, L490, L492, L495 |
| ax | L600, L602, L604, L606 |
| ay | L611, L617 |
| az | L625 |
| ba | L662, L665, L667, L670 |
| bb | L675, L677, L680, L696 |
| bc | L684, L690 |
| bd | L707, L709, L712, L788 |
| be | L719, L722, L726, L728 |
| bf | L734, L767, L780, L782 |
| bg | L755, L758, L762, L764 |
| bh | L770, L773, L777, L779 |
| bi | L799, L802, L805, L807 |
| bj | L842, L845, L848, L851 |
| bk | L852 |
| bl | Synthetic control, trigger, or scope node |
| bm | L38, L39, L41, L42, L43 |
| bn | L45, L47, L133 |
| bo | L50, L52, L132 |
| bp | L94, L105 |
| bq | L114, L117, L120 |
| br | L178, L222 |
| bs | L197, L199, L221 |
| bt | L205, L217, L220 |
| bu | L227, L270 |
| bv | L235, L254, L257 |
| bw | L243 |
| bx | L247 |
| by | L252 |
| bz | L256 |
| ca | L272, L287 |
| cb | L280, L283, L285 |
| cc | L319, L322, L326 |
| cd | L331, L360, L404 |
| ce | L351, L353, L355 |
| cf | L367, L377, L410 |
| cg | L371, L373, L376 |
| ch | L379, L382, L409 |
| ci | L392, L395, L399 |
| cj | L429 |
| ck | L433, L435, L437 |
| cl | L476, L478, L480 |
| cm | L484, L498, L597 |
| cn | Synthetic control, trigger, or scope node |
| co | L497 |
| cp | L502, L504, L576 |
| cq | L507, L509, L575 |
| cr | L514, L516, L574 |
| cs | L519, L522, L573 |
| ct | L525, L527, L572 |
| cu | L538, L540, L571 |
| cv | L545, L547, L549 |
| cw | L556, L568, L570 |
| cx | L560 |
| cy | L582 |
| cz | L586 |
| da | L619, L621, L623 |
| db | L627, L644 |
| dc | L655, L657, L698 |
| dd | L658, L671, L697 |
| de | L663, L664 |
| df | L683, L693, L695 |
| dg | L720, L721 |
| dh | L736, L745, L766 |
| di | L740, L742, L744 |
| dj | L741 |
| dk | L747, L749, L765 |
| dl | L757 |
| dm | L772 |
| dn | L800, L801 |
| do | L817, L828, L830 |
| dp | L823, L825, L827 |
| dq | L839, L841, L859 |
| dr | L853, L856, L858 |
| ds | L23 |
| dt | L24 |
| du | L25 |
| dv | L26 |
| dw | L27 |
| dx | L28 |
| dy | L31 |
| dz | L33, L34, L35 |
| ea | L36, L37 |
| eb | L48 |
| ec | L53, L54, L55 |
| ed | L58 |
| ee | L61 |
| ef | L64 |
| eg | L65, L127 |
| eh | L67, L68, L69, L70, L71 |
| ei | L72, L73, L74, L76, L77 |
| ej | L80, L81 |
| ek | L84, L85 |
| el | L88, L90 |
| em | L93 |
| en | L96, L97 |
| eo | L98, L108 |
| ep | L100, L101 |
| eq | L104 |
| er | L107 |
| es | L110, L111, L112 |
| et | L115, L116 |
| eu | L118, L119 |
| ev | L124, L125, L126 |
| ew | L138, L139, L141, L142, L143 |
| ex | L146 |
| ey | L148 |
| ez | L150 |
| fa | L152, L153 |
| fb | L154 |
| fc | L157 |
| fd | L160, L161 |
| fe | L163, L164 |
| ff | L165 |
| fg | L167, L168 |
| fh | L172 |
| fi | L176 |
| fj | L179 |
| fk | L181, L182, L183, L184 |
| fl | L185, L187 |
| fm | L189, L190, L192, L193, L194, L195 |
| fn | L201, L202 |
| fo | L204 |
| fp | L206 |
| fq | L207, L208 |
| fr | L209, L210, L211 |
| fs | L212 |
| ft | L214, L215 |
| fu | L218 |
| fv | L228, L229, L230, L231 |
| fw | L234 |
| fx | L236, L237, L238 |
| fy | L241, L242 |
| fz | L245, L246 |
| ga | L249, L250, L251 |
| gb | L255 |
| gc | L259 |
| gd | L260 |
| ge | L262 |
| gf | L263 |
| gg | L265 |
| gh | L266 |
| gi | L273, L274 |
| gj | L277, L278 |
| gk | L281, L282 |
| gl | L284 |
| gm | L291, L292, L293, L294, L295, L296 |
| gn | L307 |
| go | L310, L311 |
| gp | L314 |
| gq | L316 |
| gr | L317, L318 |
| gs | L320 |
| gt | L323, L324 |
| gu | L328, L329, L330 |
| gv | L333 |
| gw | L338, L339 |
| gx | L342 |
| gy | L345, L346 |
| gz | L348, L349, L350 |
| ha | L357, L358, L359 |
| hb | L362 |
| hc | L366 |
| hd | L368, L369, L370 |
| he | L372 |
| hf | L374 |
| hg | L378 |
| hh | L380 |
| hi | L383, L384, L385, L386 |
| hj | L387 |
| hk | L389, L390, L391 |
| hl | L393 |
| hm | L396, L397 |
| hn | L401, L402, L403 |
| ho | L406 |
| hp | L413, L414 |
| hq | L422, L423, L425, L426 |
| hr | L431 |
| hs | L434 |
| ht | L436 |
| hu | L439, L440 |
| hv | L442, L443 |
| hw | L445, L446 |
| hx | L450 |
| hy | L452, L453, L454, L455, L456, L458, L459, L460 |
| hz | L475 |
| ia | L482 |
| ib | L485 |
| ic | L487 |
| id | L489 |
| ie | L491 |
| if | L493, L494 |
| ig | L499, L500, L501 |
| ih | L503 |
| ii | L505, L506 |
| ij | L508 |
| ik | L510 |
| il | L511, L512, L513 |
| im | L515 |
| in | L517, L518 |
| io | L520, L521 |
| ip | L523 |
| iq | L526 |
| ir | L528 |
| is | L530, L531, L532, L533 |
| it | L534, L535, L536 |
| iu | L539 |
| iv | L541, L542 |
| iw | L544 |
| ix | L546 |
| iy | L548 |
| iz | L551, L552, L553, L554 |
| ja | L557, L558 |
| jb | L562 |
| jc | L564 |
| jd | L566 |
| je | L569 |
| jf | L579, L580 |
| jg | L584 |
| jh | L588 |
| ji | L590 |
| jj | L592 |
| jk | L599 |
| jl | L609 |
| jm | L612, L613, L614, L615 |
| jn | L616 |
| jo | L628, L629, L630, L631 |
| jp | L640, L641 |
| jq | L646 |
| jr | L648, L649, L650 |
| js | L653, L654 |
| jt | L656 |
| ju | L659, L660 |
| jv | L666 |
| jw | L668 |
| jx | L669 |
| jy | L672, L673 |
| jz | L676 |
| ka | L678 |
| kb | L679 |
| kc | L681 |
| kd | L682 |
| ke | L685, L686, L687, L688 |
| kf | L689 |
| kg | L692 |
| kh | L694 |
| ki | L700 |
| kj | L702, L703 |
| kk | L706 |
| kl | L708 |
| km | L710, L711 |
| kn | L713, L714, L715, L716 |
| ko | L718 |
| kp | L723, L724, L725 |
| kq | L727 |
| kr | L730 |
| ks | L732, L733 |
| kt | L735 |
| ku | L737, L738, L739 |
| kv | L743 |
| kw | L746 |
| kx | L748 |
| ky | L750, L751, L752, L753 |
| kz | L754 |
| la | L756 |
| lb | L759, L760, L761 |
| lc | L763 |
| ld | L768, L769 |
| le | L771 |
| lf | L774, L775, L776 |
| lg | L778 |
| lh | L781 |
| li | L784, L785 |
| lj | L793, L794 |
| lk | L797, L798 |
| ll | L803, L804 |
| lm | L806 |
| ln | L810 |
| lo | L811, L812, L813 |
| lp | L816 |
| lq | L818, L819, L820, L821 |
| lr | L824 |
| ls | L826 |
| lt | L829 |
| lu | L833, L834, L835 |
| lv | L838 |
| lw | L840 |
| lx | L843, L844 |
| ly | L846, L847 |
| lz | L849, L850 |
| ma | L854, L855 |
| mb | L857 |
| mc | L862, L863, L864, L865 |
| md | L21 |
| me | L29 |
| mf | L46 |
| mg | L51 |
| mh | L59 |
| mi | L62 |
| mj | L86 |
| mk | Synthetic control, trigger, or scope node |
| ml | L198 |
| mm | L219 |
| mn | L225 |
| mo | Synthetic control, trigger, or scope node |
| mp | Synthetic control, trigger, or scope node |
| mq | Synthetic control, trigger, or scope node |
| mr | L299 |
| ms | L301 |
| mt | L303 |
| mu | Synthetic control, trigger, or scope node |
| mv | L463, L464 |
| mw | L466 |
| mx | L468, L469 |
| my | L471 |
| mz | L473 |
| na | L477 |
| nb | L479 |
| nc | L601 |
| nd | L603 |
| ne | L605 |
| nf | L620 |
| ng | L622 |
| nh | Synthetic control, trigger, or scope node |
| ni | L634 |
| nj | L636 |
| nk | L638 |
| nl | L642 |
| nm | Synthetic control, trigger, or scope node |
| nn | L866, L868, L869, L871, L872, L874 |
| no | Synthetic control, trigger, or scope node |
| np | Synthetic control, trigger, or scope node |
| nq | Synthetic control, trigger, or scope node |
| nr | Synthetic control, trigger, or scope node |
| ns | Synthetic control, trigger, or scope node |
| nt | Synthetic control, trigger, or scope node |
| nu | Synthetic control, trigger, or scope node |
| nv | Synthetic control, trigger, or scope node |
| nw | Synthetic control, trigger, or scope node |
| nx | Synthetic control, trigger, or scope node |
| ny | Synthetic control, trigger, or scope node |
