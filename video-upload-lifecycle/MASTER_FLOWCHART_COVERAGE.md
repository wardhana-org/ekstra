# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

MinIO is the intended provider; its distribution, versions, deployment and guarantees remain unverified. The [four follow-up findings](README.md#open-follow-up-audit) remain open.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies follow-up finding 1's control, not a verified MinIO mechanism. Qualification is pending. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation/database tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation/database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; MinIO qualification/runtime tests are pending. Absence alone never proves multipart cleanup complete.

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `c8a2d498a0e3700635b7a55e75b3ef1cc6ae1519844bfcc2f3acba83ceab634a`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 54 | 10 | 27 |
| B | 16 | 5 | 13 |
| C | 23 | 6 | 12 |
| D | 30 | 6 | 21 |
| E | 70 | 9 | 47 |
| F | 12 | 3 | 10 |
| G | 30 | 11 | 22 |
| H | 37 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 69 | 11 | 57 |
| L | 38 | 9 | 26 |

Total: **758 source statements represented**, **758 checked**, **0 omitted**. Flowchart: **380 nodes**, **486 edges**. **80 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain.

Verify with `node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check`.

## Compact node source map

These identifiers are rendering details and may change after regeneration. Line numbers refer to VIDEO_UPLOAD_LIFECYCLE.md; several source actions can share one ordered node.

| Chart node | Source lines or purpose |
| --- | --- |
| a | L775 |
| b | L640, L687 |
| c | L566, L582 |
| d | L305, L308, L334, L343, L363, L375, L381, L407, L415 |
| e | L583, L584 |
| f | L419 |
| g | L421, L448 |
| h | L462, L465, L467, L470, L472, L474, L481, L595 |
| i | L137, L174 |
| j | L269 |
| k | L298, L300, L302, L304, L306, L309, L417 |
| l | L569, L571, L573, L575, L577, L579, L581 |
| m | L156, L170 |
| n | L486, L496 |
| o | L693, L777 |
| p | L779 |
| q | L784, L796 |
| r | L803, L819 |
| s | L825, L848 |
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
| ad | L534, L541 |
| ae | L550, L552, L554, L556, L558 |
| af | L621, L623, L625, L627, L631 |
| ag | L705, L717, L719, L771, L774 |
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
| ax | L588, L590, L592, L594 |
| ay | L599, L605 |
| az | L613 |
| ba | L650, L653, L655, L658 |
| bb | L663, L665, L668, L684 |
| bc | L672, L678 |
| bd | L695, L697, L700, L776 |
| be | L707, L710, L714, L716 |
| bf | L722, L755, L768, L770 |
| bg | L743, L746, L750, L752 |
| bh | L758, L761, L765, L767 |
| bi | L787, L790, L793, L795 |
| bj | L830, L833, L836, L839 |
| bk | L840 |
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
| cm | L484, L498, L585 |
| cn | Synthetic control, trigger, or scope node |
| co | L497 |
| cp | L510, L513, L564 |
| cq | L516, L518, L563 |
| cr | L529, L531, L562 |
| cs | L536, L538, L540 |
| ct | L547, L559, L561 |
| cu | L551 |
| cv | L570 |
| cw | L574 |
| cx | L607, L609, L611 |
| cy | L615, L632 |
| cz | L643, L645, L686 |
| da | L646, L659, L685 |
| db | L651, L652 |
| dc | L671, L681, L683 |
| dd | L708, L709 |
| de | L724, L733, L754 |
| df | L728, L730, L732 |
| dg | L729 |
| dh | L735, L737, L753 |
| di | L745 |
| dj | L760 |
| dk | L788, L789 |
| dl | L805, L816, L818 |
| dm | L811, L813, L815 |
| dn | L827, L829, L847 |
| do | L841, L844, L846 |
| dp | L23 |
| dq | L24 |
| dr | L25 |
| ds | L26 |
| dt | L27 |
| du | L28 |
| dv | L31 |
| dw | L33, L34, L35 |
| dx | L36, L37 |
| dy | L48 |
| dz | L53, L54, L55 |
| ea | L58 |
| eb | L61 |
| ec | L64 |
| ed | L65, L127 |
| ee | L67, L68, L69, L70, L71 |
| ef | L72, L73, L74, L76, L77 |
| eg | L80, L81 |
| eh | L84, L85 |
| ei | L88, L90 |
| ej | L93 |
| ek | L96, L97 |
| el | L98, L108 |
| em | L100, L101 |
| en | L104 |
| eo | L107 |
| ep | L110, L111, L112 |
| eq | L115, L116 |
| er | L118, L119 |
| es | L124, L125, L126 |
| et | L138, L139, L141, L142, L143 |
| eu | L146 |
| ev | L148 |
| ew | L150 |
| ex | L152, L153 |
| ey | L154 |
| ez | L157 |
| fa | L160, L161 |
| fb | L163, L164 |
| fc | L165 |
| fd | L167, L168 |
| fe | L172 |
| ff | L176 |
| fg | L179 |
| fh | L181, L182, L183, L184 |
| fi | L185, L187 |
| fj | L189, L190, L192, L193, L194, L195 |
| fk | L201, L202 |
| fl | L204 |
| fm | L206 |
| fn | L207, L208 |
| fo | L209, L210, L211 |
| fp | L212 |
| fq | L214, L215 |
| fr | L218 |
| fs | L228, L229, L230, L231 |
| ft | L234 |
| fu | L236, L237, L238 |
| fv | L241, L242 |
| fw | L245, L246 |
| fx | L249, L250, L251 |
| fy | L255 |
| fz | L259 |
| ga | L260 |
| gb | L262 |
| gc | L263 |
| gd | L265 |
| ge | L266 |
| gf | L273, L274 |
| gg | L277, L278 |
| gh | L281, L282 |
| gi | L284 |
| gj | L291, L292, L293, L294, L295, L296 |
| gk | L307 |
| gl | L310, L311 |
| gm | L314 |
| gn | L316 |
| go | L317, L318 |
| gp | L320 |
| gq | L323, L324 |
| gr | L328, L329, L330 |
| gs | L333 |
| gt | L338, L339 |
| gu | L342 |
| gv | L345, L346 |
| gw | L348, L349, L350 |
| gx | L357, L358, L359 |
| gy | L362 |
| gz | L366 |
| ha | L368, L369, L370 |
| hb | L372 |
| hc | L374 |
| hd | L378 |
| he | L380 |
| hf | L383, L384, L385, L386 |
| hg | L387 |
| hh | L389, L390, L391 |
| hi | L393 |
| hj | L396, L397 |
| hk | L401, L402, L403 |
| hl | L406 |
| hm | L413, L414 |
| hn | L422, L423, L425, L426 |
| ho | L431 |
| hp | L434 |
| hq | L436 |
| hr | L439, L440 |
| hs | L442, L443 |
| ht | L445, L446 |
| hu | L450 |
| hv | L452, L453, L454, L455, L456, L458, L459, L460 |
| hw | L475 |
| hx | L482 |
| hy | L485 |
| hz | L487 |
| ia | L489 |
| ib | L491 |
| ic | L493, L494 |
| id | L499, L500, L501, L502 |
| ie | L503, L504, L505, L506, L507, L508 |
| if | L511, L512 |
| ig | L514 |
| ih | L517 |
| ii | L519 |
| ij | L521, L522, L523, L524 |
| ik | L525, L526, L527 |
| il | L530 |
| im | L532, L533 |
| in | L535 |
| io | L537 |
| ip | L539 |
| iq | L542, L543, L544, L545 |
| ir | L548, L549 |
| is | L553 |
| it | L555 |
| iu | L557 |
| iv | L560 |
| iw | L567, L568 |
| ix | L572 |
| iy | L576 |
| iz | L578 |
| ja | L580 |
| jb | L587 |
| jc | L597 |
| jd | L600, L601, L602, L603 |
| je | L604 |
| jf | L616, L617, L618, L619 |
| jg | L628, L629 |
| jh | L634 |
| ji | L636, L637, L638 |
| jj | L641, L642 |
| jk | L644 |
| jl | L647, L648 |
| jm | L654 |
| jn | L656 |
| jo | L657 |
| jp | L660, L661 |
| jq | L664 |
| jr | L666 |
| js | L667 |
| jt | L669 |
| ju | L670 |
| jv | L673, L674, L675, L676 |
| jw | L677 |
| jx | L680 |
| jy | L682 |
| jz | L688 |
| ka | L690, L691 |
| kb | L694 |
| kc | L696 |
| kd | L698, L699 |
| ke | L701, L702, L703, L704 |
| kf | L706 |
| kg | L711, L712, L713 |
| kh | L715 |
| ki | L718 |
| kj | L720, L721 |
| kk | L723 |
| kl | L725, L726, L727 |
| km | L731 |
| kn | L734 |
| ko | L736 |
| kp | L738, L739, L740, L741 |
| kq | L742 |
| kr | L744 |
| ks | L747, L748, L749 |
| kt | L751 |
| ku | L756, L757 |
| kv | L759 |
| kw | L762, L763, L764 |
| kx | L766 |
| ky | L769 |
| kz | L772, L773 |
| la | L781, L782 |
| lb | L785, L786 |
| lc | L791, L792 |
| ld | L794 |
| le | L798 |
| lf | L799, L800, L801 |
| lg | L804 |
| lh | L806, L807, L808, L809 |
| li | L812 |
| lj | L814 |
| lk | L817 |
| ll | L821, L822, L823 |
| lm | L826 |
| ln | L828 |
| lo | L831, L832 |
| lp | L834, L835 |
| lq | L837, L838 |
| lr | L842, L843 |
| ls | L845 |
| lt | L850, L851, L852, L853 |
| lu | L21 |
| lv | L29 |
| lw | L46 |
| lx | L51 |
| ly | L59 |
| lz | L62 |
| ma | L86 |
| mb | Synthetic control, trigger, or scope node |
| mc | L198 |
| md | L219 |
| me | L225 |
| mf | Synthetic control, trigger, or scope node |
| mg | Synthetic control, trigger, or scope node |
| mh | Synthetic control, trigger, or scope node |
| mi | L299 |
| mj | L301 |
| mk | L303 |
| ml | Synthetic control, trigger, or scope node |
| mm | L463, L464 |
| mn | L466 |
| mo | L468, L469 |
| mp | L471 |
| mq | L473 |
| mr | L477 |
| ms | L479 |
| mt | L589 |
| mu | L591 |
| mv | L593 |
| mw | L608 |
| mx | L610 |
| my | Synthetic control, trigger, or scope node |
| mz | L622 |
| na | L624 |
| nb | L626 |
| nc | L630 |
| nd | Synthetic control, trigger, or scope node |
| ne | L854, L856, L857, L859, L860, L862 |
| nf | Synthetic control, trigger, or scope node |
| ng | Synthetic control, trigger, or scope node |
| nh | Synthetic control, trigger, or scope node |
| ni | Synthetic control, trigger, or scope node |
| nj | Synthetic control, trigger, or scope node |
| nk | Synthetic control, trigger, or scope node |
| nl | Synthetic control, trigger, or scope node |
| nm | Synthetic control, trigger, or scope node |
| nn | Synthetic control, trigger, or scope node |
| no | Synthetic control, trigger, or scope node |
| np | Synthetic control, trigger, or scope node |
