# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

MinIO is the intended provider; its distribution, versions, deployment and guarantees remain unverified. The [four follow-up findings](README.md#open-follow-up-audit) remain open.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies follow-up finding 1's control, not a verified MinIO mechanism. Qualification is pending. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation/database tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation/database/storage race tests are pending. Finding 4's multipart settlement proof remains open; expiry alone grants no quota credit.

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `e4d04fc3513931f9339da195460461f01b66cf56a9e515bcffed8d2350f9c953`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 54 | 10 | 27 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 26 | 6 | 17 |
| E | 70 | 9 | 47 |
| F | 12 | 3 | 10 |
| G | 30 | 11 | 22 |
| H | 37 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 69 | 11 | 57 |
| L | 38 | 9 | 26 |

Total: **743 source statements represented**, **743 checked**, **0 omitted**. Flowchart: **402 nodes**, **493 edges**. **79 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain.

Verify with `node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check`.

## Compact node source map

These identifiers are rendering details and may change after regeneration. Line numbers refer to VIDEO_UPLOAD_LIFECYCLE.md; several source actions can share one ordered node.

| Chart node | Source lines or purpose |
| --- | --- |
| aa | L21 |
| ab | L23 |
| ac | L24 |
| ad | L25 |
| ae | L26 |
| af | L27 |
| ag | L28 |
| ah | L29 |
| ai | L31 |
| aj | L33, L34, L35 |
| ak | L36, L37 |
| al | L38, L39, L41, L42, L43 |
| am | L45, L47, L133 |
| an | L46 |
| ao | L48 |
| ap | L50, L52, L132 |
| aq | L51 |
| ar | L53, L54, L55 |
| as | L57, L60, L63, L66, L131 |
| at | L58 |
| au | L59 |
| av | L61 |
| aw | L62 |
| ax | L64 |
| ay | L65 |
| az | L67, L68, L69, L70, L71 |
| ba | L72, L73, L74, L76, L77 |
| bb | L79, L83, L87, L130 |
| bc | L80, L81 |
| bd | L82 |
| be | L84, L85 |
| bf | L86 |
| bg | L88, L90 |
| bh | L92, L95, L99, L129 |
| bi | L93 |
| bj | L94 |
| bk | L96, L97 |
| bl | L98 |
| bm | L100, L101 |
| bn | L103, L106, L109, L123, L128 |
| bo | L104 |
| bp | L105 |
| bq | L107 |
| br | L108 |
| bs | L110, L111, L112 |
| bt | L114, L117, L120 |
| bu | L115, L116 |
| bv | L118, L119 |
| bw | L122 |
| bx | L124, L125, L126 |
| by | L127 |
| bz | L135 |
| ca | L137, L173 |
| cb | Synthetic control, trigger, or scope node |
| cc | L138, L139, L141, L142, L143 |
| cd | L145, L147, L149, L151, L172 |
| ce | L146 |
| cf | L148 |
| cg | L150 |
| ch | L152 |
| ci | L153 |
| cj | L155, L169 |
| ck | Synthetic control, trigger, or scope node |
| cl | L156 |
| cm | L158, L161, L165, L168 |
| cn | L159, L160 |
| co | L162, L163 |
| cp | L164 |
| cq | L166, L167 |
| cr | L171 |
| cs | L175 |
| ct | L177, L219 |
| cu | Synthetic control, trigger, or scope node |
| cv | L178 |
| cw | L180, L181, L182, L183 |
| cx | L184, L186 |
| cy | L188, L189, L191, L192, L193, L194 |
| cz | L196, L198, L218 |
| da | L197 |
| db | L199, L202 |
| dc | Synthetic control, trigger, or scope node |
| dd | L200, L201 |
| de | L204 |
| df | L205, L207 |
| dg | L209, L210, L211 |
| dh | L212 |
| di | L214, L217 |
| dj | Synthetic control, trigger, or scope node |
| dk | L215, L216 |
| dl | L221 |
| dm | L222 |
| dn | L224, L259 |
| do | Synthetic control, trigger, or scope node |
| dp | L225, L226, L227, L228 |
| dq | L230, L250, L253, L256 |
| dr | L231, L232, L233, L234 |
| ds | L236, L240, L244, L249 |
| dt | L237, L238 |
| du | L239 |
| dv | L241, L242 |
| dw | L243 |
| dx | L245, L246, L247 |
| dy | L248 |
| dz | L251 |
| ea | L252 |
| eb | L254 |
| ec | L255 |
| ed | L258 |
| ee | L261, L276 |
| ef | Synthetic control, trigger, or scope node |
| eg | L262, L263 |
| eh | L265, L275 |
| ei | Synthetic control, trigger, or scope node |
| ej | L266, L267 |
| ek | L269, L272, L274 |
| el | L270, L271 |
| em | L273 |
| en | L278 |
| eo | L280, L281, L282, L283, L284, L285 |
| ep | L287, L289, L291, L293, L295, L298, L406 |
| eq | L288 |
| er | L290 |
| es | L292 |
| et | L294 |
| eu | L296 |
| ev | L297 |
| ew | L299, L300 |
| ex | L302, L325, L401, L405 |
| ey | L303 |
| ez | L304, L316, L321, L324 |
| fa | L305 |
| fb | L306, L307 |
| fc | L308, L311, L315 |
| fd | L309 |
| fe | L310 |
| ff | L312, L313 |
| fg | L314 |
| fh | L317, L318, L319 |
| fi | L320 |
| fj | L322 |
| fk | L323 |
| fl | L326, L329 |
| fm | Synthetic control, trigger, or scope node |
| fn | L327, L328 |
| fo | L330, L333, L354, L400 |
| fp | L331 |
| fq | L332 |
| fr | L334, L335 |
| fs | L336, L345, L350, L353 |
| ft | L337, L338, L339 |
| fu | L340, L342, L344 |
| fv | L341 |
| fw | L343 |
| fx | L346, L347, L348 |
| fy | L349 |
| fz | L351 |
| ga | L352 |
| gb | L355 |
| gc | L356, L366, L399 |
| gd | L357, L358, L359 |
| ge | L360, L362, L365 |
| gf | L361 |
| gg | L363 |
| gh | L364 |
| gi | L367 |
| gj | L368, L371, L398 |
| gk | L369 |
| gl | L370 |
| gm | L372, L373, L374, L375 |
| gn | L376 |
| go | L377, L389, L394, L397 |
| gp | L378, L379, L380 |
| gq | L381, L384, L388 |
| gr | L382 |
| gs | L383 |
| gt | L385, L386 |
| gu | L387 |
| gv | L390, L391, L392 |
| gw | L393 |
| gx | L395 |
| gy | L396 |
| gz | L402, L403 |
| ha | L404 |
| hb | L408 |
| hc | L410, L437 |
| hd | Synthetic control, trigger, or scope node |
| he | L411, L412, L414, L415 |
| hf | L417, L427, L430, L433, L436 |
| hg | L418 |
| hh | L420 |
| hi | L422, L424, L426 |
| hj | L423 |
| hk | L425 |
| hl | L428, L429 |
| hm | L431, L432 |
| hn | L434, L435 |
| ho | L439 |
| hp | L441, L442, L443, L444, L445, L447, L448, L449 |
| hq | L451, L454, L456, L459, L461, L463, L470, L584 |
| hr | L452, L453 |
| hs | L455 |
| ht | L457, L458 |
| hu | L460 |
| hv | L462 |
| hw | L464 |
| hx | L465, L467, L469 |
| hy | L466 |
| hz | L468 |
| ia | L471 |
| ib | L473, L487, L574 |
| ic | Synthetic control, trigger, or scope node |
| id | L474 |
| ie | L475, L485 |
| if | Synthetic control, trigger, or scope node |
| ig | L476 |
| ih | L477, L479, L481, L484 |
| ii | L478 |
| ij | L480 |
| ik | L482, L483 |
| il | L486 |
| im | L488, L489, L490, L491 |
| in | L492, L493, L494, L495, L496, L497 |
| io | L499, L502, L553 |
| ip | L500, L501 |
| iq | L503 |
| ir | L505, L507, L552 |
| is | L506 |
| it | L508 |
| iu | L510, L511, L512, L513 |
| iv | L514, L515, L516 |
| iw | L518, L520, L551 |
| ix | L519 |
| iy | L521, L522 |
| iz | L523, L530 |
| ja | Synthetic control, trigger, or scope node |
| jb | L524 |
| jc | L525, L527, L529 |
| jd | L526 |
| je | L528 |
| jf | L531, L532, L533, L534 |
| jg | L536, L548, L550 |
| jh | L537, L538 |
| ji | L539, L541, L543, L545, L547 |
| jj | L540 |
| jk | L542 |
| jl | L544 |
| jm | L546 |
| jn | L549 |
| jo | L555, L571 |
| jp | Synthetic control, trigger, or scope node |
| jq | L556, L557 |
| jr | L558, L560, L562, L564, L566, L568, L570 |
| js | L559 |
| jt | L561 |
| ju | L563 |
| jv | L565 |
| jw | L567 |
| jx | L569 |
| jy | L572, L573 |
| jz | L576 |
| ka | L577, L579, L581, L583 |
| kb | L578 |
| kc | L580 |
| kd | L582 |
| ke | L586 |
| kf | L588, L594 |
| kg | Synthetic control, trigger, or scope node |
| kh | L589, L590, L591, L592 |
| ki | L593 |
| kj | L596, L598, L600 |
| kk | L597 |
| kl | L599 |
| km | L602 |
| kn | L604, L621 |
| ko | Synthetic control, trigger, or scope node |
| kp | L605, L606, L607, L608 |
| kq | L610, L612, L614, L616, L620 |
| kr | L611 |
| ks | L613 |
| kt | L615 |
| ku | L617, L618 |
| kv | L619 |
| kw | L623 |
| kx | L625, L626, L627 |
| ky | L629, L676 |
| kz | Synthetic control, trigger, or scope node |
| la | L630, L631 |
| lb | L632, L634, L675 |
| lc | L633 |
| ld | L635, L648, L674 |
| le | L636, L637 |
| lf | L639, L642, L644, L647 |
| lg | L640, L641 |
| lh | L643 |
| li | L645 |
| lj | L646 |
| lk | L649, L650 |
| ll | L652, L654, L657, L673 |
| lm | L653 |
| ln | L655 |
| lo | L656 |
| lp | L658 |
| lq | L659 |
| lr | L660, L670, L672 |
| ls | L661, L667 |
| lt | Synthetic control, trigger, or scope node |
| lu | L662, L663, L664, L665 |
| lv | L666 |
| lw | L669 |
| lx | L671 |
| ly | L677 |
| lz | L679, L680 |
| ma | L682, L766 |
| mb | Synthetic control, trigger, or scope node |
| mc | L683 |
| md | L684, L686, L689, L765 |
| me | L685 |
| mf | L687, L688 |
| mg | L690, L691, L692, L693 |
| mh | L694, L706, L708, L760, L763 |
| mi | L695 |
| mj | L696, L699, L703, L705 |
| mk | L697, L698 |
| ml | L700, L701, L702 |
| mm | L704 |
| mn | L707 |
| mo | L709, L710 |
| mp | L711, L744, L757, L759 |
| mq | L712 |
| mr | L713, L722, L743 |
| ms | L714, L715, L716 |
| mt | L717, L719, L721 |
| mu | L718 |
| mv | L720 |
| mw | L723 |
| mx | L724, L726, L742 |
| my | L725 |
| mz | L727, L728, L729, L730 |
| na | L731 |
| nb | L732, L735, L739, L741 |
| nc | L733 |
| nd | L734 |
| ne | L736, L737, L738 |
| nf | L740 |
| ng | L745, L746 |
| nh | L747, L750, L754, L756 |
| ni | L748 |
| nj | L749 |
| nk | L751, L752, L753 |
| nl | L755 |
| nm | L758 |
| nn | L761, L762 |
| no | L764 |
| np | L768 |
| nq | L770, L771 |
| nr | L773, L785 |
| ns | Synthetic control, trigger, or scope node |
| nt | L774, L775 |
| nu | L776, L779, L782, L784 |
| nv | L777, L778 |
| nw | L780, L781 |
| nx | L783 |
| ny | L787 |
| nz | L788, L789, L790 |
| oa | L792, L808 |
| ob | Synthetic control, trigger, or scope node |
| oc | L793 |
| od | L794, L805, L807 |
| oe | L795, L796, L797, L798 |
| of | L800, L802, L804 |
| og | L801 |
| oh | L803 |
| oi | L806 |
| oj | L810, L811, L812 |
| ok | L814, L837 |
| ol | Synthetic control, trigger, or scope node |
| om | L815 |
| on | L816, L818, L836 |
| oo | L817 |
| op | L819, L822, L825, L828 |
| oq | L820, L821 |
| or | L823, L824 |
| os | L826, L827 |
| ot | L829 |
| ou | L830, L833, L835 |
| ov | L831, L832 |
| ow | L834 |
| ox | L839, L840, L841, L842 |
| oy | L843, L845, L846, L848, L849, L851 |
| oz | Synthetic control, trigger, or scope node |
| pa | Synthetic control, trigger, or scope node |
| pb | Synthetic control, trigger, or scope node |
| pc | Synthetic control, trigger, or scope node |
| pd | Synthetic control, trigger, or scope node |
| pe | Synthetic control, trigger, or scope node |
| pf | Synthetic control, trigger, or scope node |
| pg | Synthetic control, trigger, or scope node |
| ph | Synthetic control, trigger, or scope node |
| pi | Synthetic control, trigger, or scope node |
| pj | Synthetic control, trigger, or scope node |
| pk | Synthetic control, trigger, or scope node |
| pl | Synthetic control, trigger, or scope node |
