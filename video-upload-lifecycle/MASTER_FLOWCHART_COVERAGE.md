# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `7aa0b6936562e4efe63535a2fa584df714fa260775deb96bc935abe771aed5f4`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 50 | 9 | 27 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 5 | 21 |
| E | 70 | 9 | 47 |
| F | 12 | 3 | 10 |
| G | 27 | 10 | 22 |
| H | 34 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 69 | 11 | 57 |
| L | 37 | 9 | 26 |

Total: **741 source statements represented**, **741 checked**, **0 omitted**. Flowchart: **402 nodes**, **495 edges**. **79 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), and finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations). Original findings 6–8 remain open.

Verify with `node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check`.

## Compact node source map

These identifiers are rendering details and may change after regeneration. Line numbers refer to VIDEO_UPLOAD_LIFECYCLE.md; several source actions can share one ordered node.

| Chart node | Source lines or purpose |
| --- | --- |
| aa | L20 |
| ab | L22 |
| ac | L23 |
| ad | L24 |
| ae | L25 |
| af | L26 |
| ag | L27 |
| ah | L28 |
| ai | L30 |
| aj | L32, L33, L35, L36, L37 |
| ak | L39, L41, L127 |
| al | L40 |
| am | L42 |
| an | L44, L46, L126 |
| ao | L45 |
| ap | L47, L48, L49 |
| aq | L51, L54, L57, L60, L125 |
| ar | L52 |
| as | L53 |
| at | L55 |
| au | L56 |
| av | L58 |
| aw | L59 |
| ax | L61, L62, L63, L64, L65 |
| ay | L66, L67, L68, L70, L71 |
| az | L73, L77, L81, L124 |
| ba | L74, L75 |
| bb | L76 |
| bc | L78, L79 |
| bd | L80 |
| be | L82, L84 |
| bf | L86, L89, L93, L123 |
| bg | L87 |
| bh | L88 |
| bi | L90, L91 |
| bj | L92 |
| bk | L94, L95 |
| bl | L97, L100, L103, L117, L122 |
| bm | L98 |
| bn | L99 |
| bo | L101 |
| bp | L102 |
| bq | L104, L105, L106 |
| br | L108, L111, L114 |
| bs | L109, L110 |
| bt | L112, L113 |
| bu | L116 |
| bv | L118, L119, L120 |
| bw | L121 |
| bx | L129 |
| by | L131, L167 |
| bz | Synthetic control, trigger, or scope node |
| ca | L132, L133, L135, L136, L137 |
| cb | L139, L141, L143, L145, L166 |
| cc | L140 |
| cd | L142 |
| ce | L144 |
| cf | L146 |
| cg | L147 |
| ch | L149, L163 |
| ci | Synthetic control, trigger, or scope node |
| cj | L150 |
| ck | L152, L155, L159, L162 |
| cl | L153, L154 |
| cm | L156, L157 |
| cn | L158 |
| co | L160, L161 |
| cp | L165 |
| cq | L169 |
| cr | L171, L213 |
| cs | Synthetic control, trigger, or scope node |
| ct | L172 |
| cu | L174, L175, L176, L177 |
| cv | L178, L180 |
| cw | L182, L183, L185, L186, L187, L188 |
| cx | L190, L192, L212 |
| cy | L191 |
| cz | L193, L196 |
| da | Synthetic control, trigger, or scope node |
| db | L194, L195 |
| dc | L198 |
| dd | L199, L201 |
| de | L203, L204, L205 |
| df | L206 |
| dg | L208, L211 |
| dh | Synthetic control, trigger, or scope node |
| di | L209, L210 |
| dj | L215 |
| dk | L217, L252 |
| dl | Synthetic control, trigger, or scope node |
| dm | L218, L219, L220, L221 |
| dn | L223, L243, L246, L249 |
| do | L224, L225, L226, L227 |
| dp | L229, L233, L237, L242 |
| dq | L230, L231 |
| dr | L232 |
| ds | L234, L235 |
| dt | L236 |
| du | L238, L239, L240 |
| dv | L241 |
| dw | L244 |
| dx | L245 |
| dy | L247 |
| dz | L248 |
| ea | L251 |
| eb | L254, L282 |
| ec | Synthetic control, trigger, or scope node |
| ed | L255, L256 |
| ee | L258, L281 |
| ef | Synthetic control, trigger, or scope node |
| eg | L259, L260 |
| eh | L262, L278, L280 |
| ei | L263, L264, L265, L266 |
| ej | L268, L271, L274, L277 |
| ek | L269, L270 |
| el | L272, L273 |
| em | L275, L276 |
| en | L279 |
| eo | L284 |
| ep | L286, L287, L288, L289, L290, L291 |
| eq | L293, L295, L297, L299, L301, L304, L412 |
| er | L294 |
| es | L296 |
| et | L298 |
| eu | L300 |
| ev | L302 |
| ew | L303 |
| ex | L305, L306 |
| ey | L308, L331, L407, L411 |
| ez | L309 |
| fa | L310, L322, L327, L330 |
| fb | L311 |
| fc | L312, L313 |
| fd | L314, L317, L321 |
| fe | L315 |
| ff | L316 |
| fg | L318, L319 |
| fh | L320 |
| fi | L323, L324, L325 |
| fj | L326 |
| fk | L328 |
| fl | L329 |
| fm | L332, L335 |
| fn | Synthetic control, trigger, or scope node |
| fo | L333, L334 |
| fp | L336, L339, L360, L406 |
| fq | L337 |
| fr | L338 |
| fs | L340, L341 |
| ft | L342, L351, L356, L359 |
| fu | L343, L344, L345 |
| fv | L346, L348, L350 |
| fw | L347 |
| fx | L349 |
| fy | L352, L353, L354 |
| fz | L355 |
| ga | L357 |
| gb | L358 |
| gc | L361 |
| gd | L362, L372, L405 |
| ge | L363, L364, L365 |
| gf | L366, L368, L371 |
| gg | L367 |
| gh | L369 |
| gi | L370 |
| gj | L373 |
| gk | L374, L377, L404 |
| gl | L375 |
| gm | L376 |
| gn | L378, L379, L380, L381 |
| go | L382 |
| gp | L383, L395, L400, L403 |
| gq | L384, L385, L386 |
| gr | L387, L390, L394 |
| gs | L388 |
| gt | L389 |
| gu | L391, L392 |
| gv | L393 |
| gw | L396, L397, L398 |
| gx | L399 |
| gy | L401 |
| gz | L402 |
| ha | L408, L409 |
| hb | L410 |
| hc | L414 |
| hd | L416, L443 |
| he | Synthetic control, trigger, or scope node |
| hf | L417, L418, L420, L421 |
| hg | L423, L433, L436, L439, L442 |
| hh | L424 |
| hi | L426 |
| hj | L428, L430, L432 |
| hk | L429 |
| hl | L431 |
| hm | L434, L435 |
| hn | L437, L438 |
| ho | L440, L441 |
| hp | L445 |
| hq | L447, L448, L449, L450, L451, L453, L454 |
| hr | L456, L459, L461, L464, L466, L468, L475, L583 |
| hs | L457, L458 |
| ht | L460 |
| hu | L462, L463 |
| hv | L465 |
| hw | L467 |
| hx | L469 |
| hy | L470, L472, L474 |
| hz | L471 |
| ia | L473 |
| ib | L476 |
| ic | L478, L492, L573 |
| id | Synthetic control, trigger, or scope node |
| ie | L479 |
| if | L480, L490 |
| ig | Synthetic control, trigger, or scope node |
| ih | L481 |
| ii | L482, L484, L486, L489 |
| ij | L483 |
| ik | L485 |
| il | L487, L488 |
| im | L491 |
| in | L493, L494, L495, L496 |
| io | L497, L498, L499 |
| ip | L501, L504, L552 |
| iq | L502, L503 |
| ir | L505 |
| is | L507, L509, L551 |
| it | L508 |
| iu | L510 |
| iv | L512, L513, L514, L515 |
| iw | L516 |
| ix | L518, L520, L550 |
| iy | L519 |
| iz | L521 |
| ja | L522, L529 |
| jb | Synthetic control, trigger, or scope node |
| jc | L523 |
| jd | L524, L526, L528 |
| je | L525 |
| jf | L527 |
| jg | L530, L531, L532, L533 |
| jh | L535, L547, L549 |
| ji | L536, L537 |
| jj | L538, L540, L542, L544, L546 |
| jk | L539 |
| jl | L541 |
| jm | L543 |
| jn | L545 |
| jo | L548 |
| jp | L554, L570 |
| jq | Synthetic control, trigger, or scope node |
| jr | L555, L556 |
| js | L557, L559, L561, L563, L565, L567, L569 |
| jt | L558 |
| ju | L560 |
| jv | L562 |
| jw | L564 |
| jx | L566 |
| jy | L568 |
| jz | L571, L572 |
| ka | L575 |
| kb | L576, L578, L580, L582 |
| kc | L577 |
| kd | L579 |
| ke | L581 |
| kf | L585 |
| kg | L587, L593 |
| kh | Synthetic control, trigger, or scope node |
| ki | L588, L589, L590, L591 |
| kj | L592 |
| kk | L595, L597, L599 |
| kl | L596 |
| km | L598 |
| kn | L601 |
| ko | L603, L620 |
| kp | Synthetic control, trigger, or scope node |
| kq | L604, L605, L606, L607 |
| kr | L609, L611, L613, L615, L619 |
| ks | L610 |
| kt | L612 |
| ku | L614 |
| kv | L616, L617 |
| kw | L618 |
| kx | L622 |
| ky | L624, L625, L626 |
| kz | L628, L675 |
| la | Synthetic control, trigger, or scope node |
| lb | L629, L630 |
| lc | L631, L633, L674 |
| ld | L632 |
| le | L634, L647, L673 |
| lf | L635, L636 |
| lg | L638, L641, L643, L646 |
| lh | L639, L640 |
| li | L642 |
| lj | L644 |
| lk | L645 |
| ll | L648, L649 |
| lm | L651, L653, L656, L672 |
| ln | L652 |
| lo | L654 |
| lp | L655 |
| lq | L657 |
| lr | L658 |
| ls | L659, L669, L671 |
| lt | L660, L666 |
| lu | Synthetic control, trigger, or scope node |
| lv | L661, L662, L663, L664 |
| lw | L665 |
| lx | L668 |
| ly | L670 |
| lz | L676 |
| ma | L678, L679 |
| mb | L681, L765 |
| mc | Synthetic control, trigger, or scope node |
| md | L682 |
| me | L683, L685, L688, L764 |
| mf | L684 |
| mg | L686, L687 |
| mh | L689, L690, L691, L692 |
| mi | L693, L705, L707, L759, L762 |
| mj | L694 |
| mk | L695, L698, L702, L704 |
| ml | L696, L697 |
| mm | L699, L700, L701 |
| mn | L703 |
| mo | L706 |
| mp | L708, L709 |
| mq | L710, L743, L756, L758 |
| mr | L711 |
| ms | L712, L721, L742 |
| mt | L713, L714, L715 |
| mu | L716, L718, L720 |
| mv | L717 |
| mw | L719 |
| mx | L722 |
| my | L723, L725, L741 |
| mz | L724 |
| na | L726, L727, L728, L729 |
| nb | L730 |
| nc | L731, L734, L738, L740 |
| nd | L732 |
| ne | L733 |
| nf | L735, L736, L737 |
| ng | L739 |
| nh | L744, L745 |
| ni | L746, L749, L753, L755 |
| nj | L747 |
| nk | L748 |
| nl | L750, L751, L752 |
| nm | L754 |
| nn | L757 |
| no | L760, L761 |
| np | L763 |
| nq | L767 |
| nr | L769, L770 |
| ns | L772, L784 |
| nt | Synthetic control, trigger, or scope node |
| nu | L773, L774 |
| nv | L775, L778, L781, L783 |
| nw | L776, L777 |
| nx | L779, L780 |
| ny | L782 |
| nz | L786 |
| oa | L787, L788, L789 |
| ob | L791, L807 |
| oc | Synthetic control, trigger, or scope node |
| od | L792 |
| oe | L793, L804, L806 |
| of | L794, L795, L796, L797 |
| og | L799, L801, L803 |
| oh | L800 |
| oi | L802 |
| oj | L805 |
| ok | L809, L810, L811 |
| ol | L813, L836 |
| om | Synthetic control, trigger, or scope node |
| on | L814 |
| oo | L815, L817, L835 |
| op | L816 |
| oq | L818, L821, L824, L827 |
| or | L819, L820 |
| os | L822, L823 |
| ot | L825, L826 |
| ou | L828 |
| ov | L829, L832, L834 |
| ow | L830, L831 |
| ox | L833 |
| oy | L838, L839, L840, L841 |
| oz | L843, L844, L846, L847, L849 |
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
