# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

MinIO is the intended provider; its distribution, versions, deployment and guarantees remain unverified. The [four follow-up findings](README.md#open-follow-up-audit) remain open.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies follow-up finding 1's control, not a verified MinIO mechanism. Qualification is pending. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation/database tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation/database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; MinIO qualification/runtime tests are pending. Absence alone never proves multipart cleanup complete.

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `5c94b2b6b319522e512b5ea5040a45b7ce8905a003015e8433041bf67edf2823`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 54 | 10 | 27 |
| B | 16 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 30 | 6 | 21 |
| E | 70 | 9 | 47 |
| F | 12 | 3 | 10 |
| G | 30 | 11 | 22 |
| H | 37 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 69 | 11 | 57 |
| L | 38 | 9 | 26 |

Total: **752 source statements represented**, **752 checked**, **0 omitted**. Flowchart: **394 nodes**, **488 edges**. **80 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain.

Verify with `node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check`.

## Compact node source map

These identifiers are rendering details and may change after regeneration. Line numbers refer to VIDEO_UPLOAD_LIFECYCLE.md; several source actions can share one ordered node.

| Chart node | Source lines or purpose |
| --- | --- |
| a | L773 |
| b | L638, L685 |
| c | L417 |
| d | L564, L580 |
| e | L581, L582 |
| f | L419, L446 |
| g | L460, L463, L465, L468, L470, L472, L479, L593 |
| h | L137, L174 |
| i | L267 |
| j | L287 |
| k | L296, L298, L300, L302, L304, L307, L415 |
| l | L567, L569, L571, L573, L575, L577, L579 |
| m | L135 |
| n | L156, L170 |
| o | L484, L494 |
| p | L691, L775 |
| q | L777 |
| r | L782, L794 |
| s | L801, L817 |
| t | L823, L846 |
| u | Synthetic control, trigger, or scope node |
| v | L57, L60, L63, L66, L131 |
| w | L103, L106, L109, L123, L128 |
| x | L145, L147, L149, L151, L173 |
| y | L222 |
| z | L231, L256, L259, L262, L265 |
| aa | L274, L284 |
| ab | L426, L436, L439, L442, L445 |
| ac | L532, L539 |
| ad | L548, L550, L552, L554, L556 |
| ae | L619, L621, L623, L625, L629 |
| af | L703, L715, L717, L769, L772 |
| ag | L38, L39, L41, L42, L43 |
| ah | L79, L83, L87, L130 |
| ai | L92, L95, L99, L129 |
| aj | L159, L162, L166, L169 |
| ak | L200, L203 |
| al | L215, L218 |
| am | L238, L242, L246, L251 |
| an | L311, L334, L410, L414 |
| ao | L313, L325, L330, L333 |
| ap | L335, L338 |
| aq | L339, L342, L363, L409 |
| ar | L345, L354, L359, L362 |
| as | L386, L398, L403, L406 |
| at | L486, L488, L490, L493 |
| au | L586, L588, L590, L592 |
| av | L597, L603 |
| aw | L611 |
| ax | L648, L651, L653, L656 |
| ay | L661, L663, L666, L682 |
| az | L670, L676 |
| ba | L693, L695, L698, L774 |
| bb | L705, L708, L712, L714 |
| bc | L720, L753, L766, L768 |
| bd | L741, L744, L748, L750 |
| be | L756, L759, L763, L765 |
| bf | L785, L788, L791, L793 |
| bg | L828, L831, L834, L837 |
| bh | L838 |
| bi | Synthetic control, trigger, or scope node |
| bj | L45, L47, L133 |
| bk | L50, L52, L132 |
| bl | L114, L117, L120 |
| bm | L122 |
| bn | L178, L220 |
| bo | L197, L199, L219 |
| bp | L225, L268 |
| bq | L233, L252, L255 |
| br | L241 |
| bs | L245 |
| bt | L250 |
| bu | L254 |
| bv | L270, L285 |
| bw | L278, L281, L283 |
| bx | L317, L320, L324 |
| by | L349, L351, L353 |
| bz | L365, L375, L408 |
| ca | L369, L371, L374 |
| cb | L377, L380, L407 |
| cc | L390, L393, L397 |
| cd | L427 |
| ce | L431, L433, L435 |
| cf | L474, L476, L478 |
| cg | L482, L496, L583 |
| ch | Synthetic control, trigger, or scope node |
| ci | L495 |
| cj | L508, L511, L562 |
| ck | L514, L516, L561 |
| cl | L527, L529, L560 |
| cm | L534, L536, L538 |
| cn | L545, L557, L559 |
| co | L549 |
| cp | L568 |
| cq | L572 |
| cr | L605, L607, L609 |
| cs | L613, L630 |
| ct | L641, L643, L684 |
| cu | L644, L657, L683 |
| cv | L649, L650 |
| cw | L669, L679, L681 |
| cx | L706, L707 |
| cy | L722, L731, L752 |
| cz | L726, L728, L730 |
| da | L727 |
| db | L733, L735, L751 |
| dc | L743 |
| dd | L758 |
| de | L786, L787 |
| df | L803, L814, L816 |
| dg | L809, L811, L813 |
| dh | L825, L827, L845 |
| di | L839, L842, L844 |
| dj | L23 |
| dk | L24 |
| dl | L25 |
| dm | L26 |
| dn | L27 |
| do | L28 |
| dp | L31 |
| dq | L33, L34, L35 |
| dr | L36, L37 |
| ds | L48 |
| dt | L53, L54, L55 |
| du | L58 |
| dv | L61 |
| dw | L64 |
| dx | L67, L68, L69, L70, L71 |
| dy | L72, L73, L74, L76, L77 |
| dz | L80, L81 |
| ea | L82 |
| eb | L84, L85 |
| ec | L88, L90 |
| ed | L93 |
| ee | L94 |
| ef | L96, L97 |
| eg | L100, L101 |
| eh | L104 |
| ei | L105 |
| ej | L107 |
| ek | L110, L111, L112 |
| el | L115, L116 |
| em | L118, L119 |
| en | L124, L125, L126 |
| eo | L138, L139, L141, L142, L143 |
| ep | L146 |
| eq | L148 |
| er | L150 |
| es | L152, L153 |
| et | L154 |
| eu | L157 |
| ev | L160, L161 |
| ew | L163, L164 |
| ex | L165 |
| ey | L167, L168 |
| ez | L172 |
| fa | L176 |
| fb | L179 |
| fc | L181, L182, L183, L184 |
| fd | L185, L187 |
| fe | L189, L190, L192, L193, L194, L195 |
| ff | L201, L202 |
| fg | L205 |
| fh | L206, L208 |
| fi | L210, L211, L212 |
| fj | L213 |
| fk | L216, L217 |
| fl | L226, L227, L228, L229 |
| fm | L232 |
| fn | L234, L235, L236 |
| fo | L239, L240 |
| fp | L243, L244 |
| fq | L247, L248, L249 |
| fr | L253 |
| fs | L257 |
| ft | L258 |
| fu | L260 |
| fv | L261 |
| fw | L263 |
| fx | L264 |
| fy | L271, L272 |
| fz | L275, L276 |
| ga | L279, L280 |
| gb | L282 |
| gc | L289, L290, L291, L292, L293, L294 |
| gd | L305 |
| ge | L308, L309 |
| gf | L312 |
| gg | L314 |
| gh | L315, L316 |
| gi | L318 |
| gj | L319 |
| gk | L321, L322 |
| gl | L323 |
| gm | L326, L327, L328 |
| gn | L331 |
| go | L336, L337 |
| gp | L340 |
| gq | L343, L344 |
| gr | L346, L347, L348 |
| gs | L350 |
| gt | L352 |
| gu | L355, L356, L357 |
| gv | L360 |
| gw | L364 |
| gx | L366, L367, L368 |
| gy | L370 |
| gz | L372 |
| ha | L376 |
| hb | L378 |
| hc | L381, L382, L383, L384 |
| hd | L385 |
| he | L387, L388, L389 |
| hf | L391 |
| hg | L392 |
| hh | L394, L395 |
| hi | L396 |
| hj | L399, L400, L401 |
| hk | L404 |
| hl | L411, L412 |
| hm | L420, L421, L423, L424 |
| hn | L429 |
| ho | L432 |
| hp | L434 |
| hq | L437, L438 |
| hr | L440, L441 |
| hs | L443, L444 |
| ht | L448 |
| hu | L450, L451, L452, L453, L454, L456, L457, L458 |
| hv | L473 |
| hw | L480 |
| hx | L483 |
| hy | L485 |
| hz | L487 |
| ia | L489 |
| ib | L491, L492 |
| ic | L497, L498, L499, L500 |
| id | L501, L502, L503, L504, L505, L506 |
| ie | L509, L510 |
| if | L512 |
| ig | L515 |
| ih | L517 |
| ii | L519, L520, L521, L522 |
| ij | L523, L524, L525 |
| ik | L528 |
| il | L530, L531 |
| im | L533 |
| in | L535 |
| io | L537 |
| ip | L540, L541, L542, L543 |
| iq | L546, L547 |
| ir | L551 |
| is | L553 |
| it | L555 |
| iu | L558 |
| iv | L565, L566 |
| iw | L570 |
| ix | L574 |
| iy | L576 |
| iz | L578 |
| ja | L585 |
| jb | L595 |
| jc | L598, L599, L600, L601 |
| jd | L602 |
| je | L614, L615, L616, L617 |
| jf | L626, L627 |
| jg | L632 |
| jh | L634, L635, L636 |
| ji | L639, L640 |
| jj | L642 |
| jk | L645, L646 |
| jl | L652 |
| jm | L654 |
| jn | L655 |
| jo | L658, L659 |
| jp | L662 |
| jq | L664 |
| jr | L665 |
| js | L667 |
| jt | L668 |
| ju | L671, L672, L673, L674 |
| jv | L675 |
| jw | L678 |
| jx | L680 |
| jy | L686 |
| jz | L688, L689 |
| ka | L692 |
| kb | L694 |
| kc | L696, L697 |
| kd | L699, L700, L701, L702 |
| ke | L704 |
| kf | L709, L710, L711 |
| kg | L713 |
| kh | L716 |
| ki | L718, L719 |
| kj | L721 |
| kk | L723, L724, L725 |
| kl | L729 |
| km | L732 |
| kn | L734 |
| ko | L736, L737, L738, L739 |
| kp | L740 |
| kq | L742 |
| kr | L745, L746, L747 |
| ks | L749 |
| kt | L754, L755 |
| ku | L757 |
| kv | L760, L761, L762 |
| kw | L764 |
| kx | L767 |
| ky | L770, L771 |
| kz | L779, L780 |
| la | L783, L784 |
| lb | L789, L790 |
| lc | L792 |
| ld | L796 |
| le | L797, L798, L799 |
| lf | L802 |
| lg | L804, L805, L806, L807 |
| lh | L810 |
| li | L812 |
| lj | L815 |
| lk | L819, L820, L821 |
| ll | L824 |
| lm | L826 |
| ln | L829, L830 |
| lo | L832, L833 |
| lp | L835, L836 |
| lq | L840, L841 |
| lr | L843 |
| ls | L848, L849, L850, L851 |
| lt | L21 |
| lu | L29 |
| lv | L46 |
| lw | L51 |
| lx | L59 |
| ly | L62 |
| lz | L65 |
| ma | L86 |
| mb | L98 |
| mc | L108 |
| md | L127 |
| me | Synthetic control, trigger, or scope node |
| mf | L198 |
| mg | L223 |
| mh | Synthetic control, trigger, or scope node |
| mi | Synthetic control, trigger, or scope node |
| mj | Synthetic control, trigger, or scope node |
| mk | L297 |
| ml | L299 |
| mm | L301 |
| mn | L303 |
| mo | L306 |
| mp | L329 |
| mq | L332 |
| mr | L341 |
| ms | L358 |
| mt | L361 |
| mu | L373 |
| mv | L379 |
| mw | L402 |
| mx | L405 |
| my | L413 |
| mz | Synthetic control, trigger, or scope node |
| na | L461, L462 |
| nb | L464 |
| nc | L466, L467 |
| nd | L469 |
| ne | L471 |
| nf | L475 |
| ng | L477 |
| nh | L587 |
| ni | L589 |
| nj | L591 |
| nk | L606 |
| nl | L608 |
| nm | Synthetic control, trigger, or scope node |
| nn | L620 |
| no | L622 |
| np | L624 |
| nq | L628 |
| nr | Synthetic control, trigger, or scope node |
| ns | L852, L854, L855, L857, L858, L860 |
| nt | Synthetic control, trigger, or scope node |
| nu | Synthetic control, trigger, or scope node |
| nv | Synthetic control, trigger, or scope node |
| nw | Synthetic control, trigger, or scope node |
| nx | Synthetic control, trigger, or scope node |
| ny | Synthetic control, trigger, or scope node |
| nz | Synthetic control, trigger, or scope node |
| oa | Synthetic control, trigger, or scope node |
| ob | Synthetic control, trigger, or scope node |
| oc | Synthetic control, trigger, or scope node |
| od | Synthetic control, trigger, or scope node |
