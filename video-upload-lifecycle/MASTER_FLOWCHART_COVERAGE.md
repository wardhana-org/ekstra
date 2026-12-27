# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

MinIO is the intended provider; its distribution, versions, deployment and guarantees remain unverified. The [four follow-up findings](README.md#open-follow-up-audit) remain open.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies follow-up finding 1's control, not a verified MinIO mechanism. Qualification is pending. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation/database tests are pending. Findings 3–4 remain open.

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `4bbef6556446374434ca5b28377bf15d7bf7b060a16ed610852a6aacf9495f96`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 54 | 10 | 27 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 6 | 21 |
| E | 70 | 9 | 47 |
| F | 12 | 3 | 10 |
| G | 30 | 11 | 22 |
| H | 37 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 69 | 11 | 57 |
| L | 38 | 9 | 26 |

Total: **755 source statements represented**, **755 checked**, **0 omitted**. Flowchart: **405 nodes**, **499 edges**. **82 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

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
| ee | L261, L289 |
| ef | Synthetic control, trigger, or scope node |
| eg | L262, L263 |
| eh | L265, L288 |
| ei | Synthetic control, trigger, or scope node |
| ej | L266, L267 |
| ek | L269, L285, L287 |
| el | L270, L271, L272, L273 |
| em | L275, L278, L281, L284 |
| en | L276, L277 |
| eo | L279, L280 |
| ep | L282, L283 |
| eq | L286 |
| er | L291 |
| es | L293, L294, L295, L296, L297, L298 |
| et | L300, L302, L304, L306, L308, L311, L419 |
| eu | L301 |
| ev | L303 |
| ew | L305 |
| ex | L307 |
| ey | L309 |
| ez | L310 |
| fa | L312, L313 |
| fb | L315, L338, L414, L418 |
| fc | L316 |
| fd | L317, L329, L334, L337 |
| fe | L318 |
| ff | L319, L320 |
| fg | L321, L324, L328 |
| fh | L322 |
| fi | L323 |
| fj | L325, L326 |
| fk | L327 |
| fl | L330, L331, L332 |
| fm | L333 |
| fn | L335 |
| fo | L336 |
| fp | L339, L342 |
| fq | Synthetic control, trigger, or scope node |
| fr | L340, L341 |
| fs | L343, L346, L367, L413 |
| ft | L344 |
| fu | L345 |
| fv | L347, L348 |
| fw | L349, L358, L363, L366 |
| fx | L350, L351, L352 |
| fy | L353, L355, L357 |
| fz | L354 |
| ga | L356 |
| gb | L359, L360, L361 |
| gc | L362 |
| gd | L364 |
| ge | L365 |
| gf | L368 |
| gg | L369, L379, L412 |
| gh | L370, L371, L372 |
| gi | L373, L375, L378 |
| gj | L374 |
| gk | L376 |
| gl | L377 |
| gm | L380 |
| gn | L381, L384, L411 |
| go | L382 |
| gp | L383 |
| gq | L385, L386, L387, L388 |
| gr | L389 |
| gs | L390, L402, L407, L410 |
| gt | L391, L392, L393 |
| gu | L394, L397, L401 |
| gv | L395 |
| gw | L396 |
| gx | L398, L399 |
| gy | L400 |
| gz | L403, L404, L405 |
| ha | L406 |
| hb | L408 |
| hc | L409 |
| hd | L415, L416 |
| he | L417 |
| hf | L421 |
| hg | L423, L450 |
| hh | Synthetic control, trigger, or scope node |
| hi | L424, L425, L427, L428 |
| hj | L430, L440, L443, L446, L449 |
| hk | L431 |
| hl | L433 |
| hm | L435, L437, L439 |
| hn | L436 |
| ho | L438 |
| hp | L441, L442 |
| hq | L444, L445 |
| hr | L447, L448 |
| hs | L452 |
| ht | L454, L455, L456, L457, L458, L460, L461, L462 |
| hu | L464, L467, L469, L472, L474, L476, L483, L597 |
| hv | L465, L466 |
| hw | L468 |
| hx | L470, L471 |
| hy | L473 |
| hz | L475 |
| ia | L477 |
| ib | L478, L480, L482 |
| ic | L479 |
| id | L481 |
| ie | L484 |
| if | L486, L500, L587 |
| ig | Synthetic control, trigger, or scope node |
| ih | L487 |
| ii | L488, L498 |
| ij | Synthetic control, trigger, or scope node |
| ik | L489 |
| il | L490, L492, L494, L497 |
| im | L491 |
| in | L493 |
| io | L495, L496 |
| ip | L499 |
| iq | L501, L502, L503, L504 |
| ir | L505, L506, L507, L508, L509, L510 |
| is | L512, L515, L566 |
| it | L513, L514 |
| iu | L516 |
| iv | L518, L520, L565 |
| iw | L519 |
| ix | L521 |
| iy | L523, L524, L525, L526 |
| iz | L527, L528, L529 |
| ja | L531, L533, L564 |
| jb | L532 |
| jc | L534, L535 |
| jd | L536, L543 |
| je | Synthetic control, trigger, or scope node |
| jf | L537 |
| jg | L538, L540, L542 |
| jh | L539 |
| ji | L541 |
| jj | L544, L545, L546, L547 |
| jk | L549, L561, L563 |
| jl | L550, L551 |
| jm | L552, L554, L556, L558, L560 |
| jn | L553 |
| jo | L555 |
| jp | L557 |
| jq | L559 |
| jr | L562 |
| js | L568, L584 |
| jt | Synthetic control, trigger, or scope node |
| ju | L569, L570 |
| jv | L571, L573, L575, L577, L579, L581, L583 |
| jw | L572 |
| jx | L574 |
| jy | L576 |
| jz | L578 |
| ka | L580 |
| kb | L582 |
| kc | L585, L586 |
| kd | L589 |
| ke | L590, L592, L594, L596 |
| kf | L591 |
| kg | L593 |
| kh | L595 |
| ki | L599 |
| kj | L601, L607 |
| kk | Synthetic control, trigger, or scope node |
| kl | L602, L603, L604, L605 |
| km | L606 |
| kn | L609, L611, L613 |
| ko | L610 |
| kp | L612 |
| kq | L615 |
| kr | L617, L634 |
| ks | Synthetic control, trigger, or scope node |
| kt | L618, L619, L620, L621 |
| ku | L623, L625, L627, L629, L633 |
| kv | L624 |
| kw | L626 |
| kx | L628 |
| ky | L630, L631 |
| kz | L632 |
| la | L636 |
| lb | L638, L639, L640 |
| lc | L642, L689 |
| ld | Synthetic control, trigger, or scope node |
| le | L643, L644 |
| lf | L645, L647, L688 |
| lg | L646 |
| lh | L648, L661, L687 |
| li | L649, L650 |
| lj | L652, L655, L657, L660 |
| lk | L653, L654 |
| ll | L656 |
| lm | L658 |
| ln | L659 |
| lo | L662, L663 |
| lp | L665, L667, L670, L686 |
| lq | L666 |
| lr | L668 |
| ls | L669 |
| lt | L671 |
| lu | L672 |
| lv | L673, L683, L685 |
| lw | L674, L680 |
| lx | Synthetic control, trigger, or scope node |
| ly | L675, L676, L677, L678 |
| lz | L679 |
| ma | L682 |
| mb | L684 |
| mc | L690 |
| md | L692, L693 |
| me | L695, L779 |
| mf | Synthetic control, trigger, or scope node |
| mg | L696 |
| mh | L697, L699, L702, L778 |
| mi | L698 |
| mj | L700, L701 |
| mk | L703, L704, L705, L706 |
| ml | L707, L719, L721, L773, L776 |
| mm | L708 |
| mn | L709, L712, L716, L718 |
| mo | L710, L711 |
| mp | L713, L714, L715 |
| mq | L717 |
| mr | L720 |
| ms | L722, L723 |
| mt | L724, L757, L770, L772 |
| mu | L725 |
| mv | L726, L735, L756 |
| mw | L727, L728, L729 |
| mx | L730, L732, L734 |
| my | L731 |
| mz | L733 |
| na | L736 |
| nb | L737, L739, L755 |
| nc | L738 |
| nd | L740, L741, L742, L743 |
| ne | L744 |
| nf | L745, L748, L752, L754 |
| ng | L746 |
| nh | L747 |
| ni | L749, L750, L751 |
| nj | L753 |
| nk | L758, L759 |
| nl | L760, L763, L767, L769 |
| nm | L761 |
| nn | L762 |
| no | L764, L765, L766 |
| np | L768 |
| nq | L771 |
| nr | L774, L775 |
| ns | L777 |
| nt | L781 |
| nu | L783, L784 |
| nv | L786, L798 |
| nw | Synthetic control, trigger, or scope node |
| nx | L787, L788 |
| ny | L789, L792, L795, L797 |
| nz | L790, L791 |
| oa | L793, L794 |
| ob | L796 |
| oc | L800 |
| od | L801, L802, L803 |
| oe | L805, L821 |
| of | Synthetic control, trigger, or scope node |
| og | L806 |
| oh | L807, L818, L820 |
| oi | L808, L809, L810, L811 |
| oj | L813, L815, L817 |
| ok | L814 |
| ol | L816 |
| om | L819 |
| on | L823, L824, L825 |
| oo | L827, L850 |
| op | Synthetic control, trigger, or scope node |
| oq | L828 |
| or | L829, L831, L849 |
| os | L830 |
| ot | L832, L835, L838, L841 |
| ou | L833, L834 |
| ov | L836, L837 |
| ow | L839, L840 |
| ox | L842 |
| oy | L843, L846, L848 |
| oz | L844, L845 |
| pa | L847 |
| pb | L852, L853, L854, L855 |
| pc | L856, L858, L859, L861, L862, L864 |
| pd | Synthetic control, trigger, or scope node |
| pe | Synthetic control, trigger, or scope node |
| pf | Synthetic control, trigger, or scope node |
| pg | Synthetic control, trigger, or scope node |
| ph | Synthetic control, trigger, or scope node |
| pi | Synthetic control, trigger, or scope node |
| pj | Synthetic control, trigger, or scope node |
| pk | Synthetic control, trigger, or scope node |
| pl | Synthetic control, trigger, or scope node |
| pm | Synthetic control, trigger, or scope node |
| pn | Synthetic control, trigger, or scope node |
| po | Synthetic control, trigger, or scope node |
