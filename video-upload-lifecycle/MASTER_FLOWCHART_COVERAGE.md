# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `796bb3600f68c593cd6ff919ce532a6be4b2e91fe243b88191a898ee1c09f33e`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 50 | 9 | 27 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 5 | 21 |
| E | 66 | 9 | 44 |
| F | 12 | 3 | 10 |
| G | 27 | 10 | 22 |
| H | 33 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 65 | 11 | 54 |
| L | 37 | 8 | 26 |

Total: **725 source statements represented**, **725 checked**, **0 omitted**. Flowchart: **395 nodes**, **486 edges**. **76 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), and combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy). Original findings 4–8 remain open.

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
| eq | L293, L295, L297, L299, L301, L304, L405 |
| er | L294 |
| es | L296 |
| et | L298 |
| eu | L300 |
| ev | L302 |
| ew | L303 |
| ex | L305, L306 |
| ey | L308, L331, L400, L404 |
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
| fp | L336, L339, L360, L399 |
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
| gd | L362, L365, L398 |
| ge | L363 |
| gf | L364 |
| gg | L366 |
| gh | L367, L370, L397 |
| gi | L368 |
| gj | L369 |
| gk | L371, L372, L373, L374 |
| gl | L375 |
| gm | L376, L388, L393, L396 |
| gn | L377, L378, L379 |
| go | L380, L383, L387 |
| gp | L381 |
| gq | L382 |
| gr | L384, L385 |
| gs | L386 |
| gt | L389, L390, L391 |
| gu | L392 |
| gv | L394 |
| gw | L395 |
| gx | L401, L402 |
| gy | L403 |
| gz | L407 |
| ha | L409, L436 |
| hb | Synthetic control, trigger, or scope node |
| hc | L410, L411, L413, L414 |
| hd | L416, L426, L429, L432, L435 |
| he | L417 |
| hf | L419 |
| hg | L421, L423, L425 |
| hh | L422 |
| hi | L424 |
| hj | L427, L428 |
| hk | L430, L431 |
| hl | L433, L434 |
| hm | L438 |
| hn | L440, L441, L442, L443, L444, L446, L447 |
| ho | L449, L452, L454, L457, L459, L461, L468, L575 |
| hp | L450, L451 |
| hq | L453 |
| hr | L455, L456 |
| hs | L458 |
| ht | L460 |
| hu | L462 |
| hv | L463, L465, L467 |
| hw | L464 |
| hx | L466 |
| hy | L469 |
| hz | L471, L485, L565 |
| ia | Synthetic control, trigger, or scope node |
| ib | L472 |
| ic | L473, L483 |
| id | Synthetic control, trigger, or scope node |
| ie | L474 |
| if | L475, L477, L479, L482 |
| ig | L476 |
| ih | L478 |
| ii | L480, L481 |
| ij | L484 |
| ik | L486, L487, L488, L489 |
| il | L490, L491, L492 |
| im | L494, L497, L545 |
| in | L495, L496 |
| io | L498 |
| ip | L500, L502, L544 |
| iq | L501 |
| ir | L503 |
| is | L505, L506, L507, L508 |
| it | L509 |
| iu | L511, L513, L543 |
| iv | L512 |
| iw | L514 |
| ix | L515, L522 |
| iy | Synthetic control, trigger, or scope node |
| iz | L516 |
| ja | L517, L519, L521 |
| jb | L518 |
| jc | L520 |
| jd | L523, L524, L525, L526 |
| je | L528, L540, L542 |
| jf | L529, L530 |
| jg | L531, L533, L535, L537, L539 |
| jh | L532 |
| ji | L534 |
| jj | L536 |
| jk | L538 |
| jl | L541 |
| jm | L547, L563 |
| jn | Synthetic control, trigger, or scope node |
| jo | L548, L549 |
| jp | L550, L552, L554, L556, L558, L560, L562 |
| jq | L551 |
| jr | L553 |
| js | L555 |
| jt | L557 |
| ju | L559 |
| jv | L561 |
| jw | L564 |
| jx | L567 |
| jy | L568, L570, L572, L574 |
| jz | L569 |
| ka | L571 |
| kb | L573 |
| kc | L577 |
| kd | L579, L585 |
| ke | Synthetic control, trigger, or scope node |
| kf | L580, L581, L582, L583 |
| kg | L584 |
| kh | L587, L589, L591 |
| ki | L588 |
| kj | L590 |
| kk | L593 |
| kl | L595, L612 |
| km | Synthetic control, trigger, or scope node |
| kn | L596, L597, L598, L599 |
| ko | L601, L603, L605, L607, L611 |
| kp | L602 |
| kq | L604 |
| kr | L606 |
| ks | L608, L609 |
| kt | L610 |
| ku | L614 |
| kv | L616, L617, L618 |
| kw | L620, L667 |
| kx | Synthetic control, trigger, or scope node |
| ky | L621, L622 |
| kz | L623, L625, L666 |
| la | L624 |
| lb | L626, L639, L665 |
| lc | L627, L628 |
| ld | L630, L633, L635, L638 |
| le | L631, L632 |
| lf | L634 |
| lg | L636 |
| lh | L637 |
| li | L640, L641 |
| lj | L643, L645, L648, L664 |
| lk | L644 |
| ll | L646 |
| lm | L647 |
| ln | L649 |
| lo | L650 |
| lp | L651, L661, L663 |
| lq | L652, L658 |
| lr | Synthetic control, trigger, or scope node |
| ls | L653, L654, L655, L656 |
| lt | L657 |
| lu | L660 |
| lv | L662 |
| lw | L668 |
| lx | L670, L671 |
| ly | L673, L750 |
| lz | Synthetic control, trigger, or scope node |
| ma | L674 |
| mb | L675, L677, L680, L749 |
| mc | L676 |
| md | L678, L679 |
| me | L681, L682, L683, L684 |
| mf | L685, L697, L699, L744, L747 |
| mg | L686 |
| mh | L687, L690, L694, L696 |
| mi | L688, L689 |
| mj | L691, L692, L693 |
| mk | L695 |
| ml | L698 |
| mm | L700, L701 |
| mn | L702, L728, L741, L743 |
| mo | L703 |
| mp | L704, L706, L727 |
| mq | L705 |
| mr | L707 |
| ms | L708, L710, L726 |
| mt | L709 |
| mu | L711, L712, L713, L714 |
| mv | L715 |
| mw | L716, L719, L723, L725 |
| mx | L717 |
| my | L718 |
| mz | L720, L721, L722 |
| na | L724 |
| nb | L729, L730 |
| nc | L731, L734, L738, L740 |
| nd | L732 |
| ne | L733 |
| nf | L735, L736, L737 |
| ng | L739 |
| nh | L742 |
| ni | L745, L746 |
| nj | L748 |
| nk | L752 |
| nl | L754, L755 |
| nm | L757, L769 |
| nn | Synthetic control, trigger, or scope node |
| no | L758, L759 |
| np | L760, L763, L766, L768 |
| nq | L761, L762 |
| nr | L764, L765 |
| ns | L767 |
| nt | L771, L772, L773 |
| nu | L775, L791 |
| nv | Synthetic control, trigger, or scope node |
| nw | L776 |
| nx | L777, L788, L790 |
| ny | L778, L779, L780, L781 |
| nz | L783, L785, L787 |
| oa | L784 |
| ob | L786 |
| oc | L789 |
| od | L793, L794, L795 |
| oe | L797, L820 |
| of | Synthetic control, trigger, or scope node |
| og | L798 |
| oh | L799, L801, L819 |
| oi | L800 |
| oj | L802, L805, L808, L811 |
| ok | L803, L804 |
| ol | L806, L807 |
| om | L809, L810 |
| on | L812 |
| oo | L813, L816, L818 |
| op | L814, L815 |
| oq | L817 |
| or | L822, L823, L824, L825 |
| os | L827, L828, L830, L831, L833 |
| ot | Synthetic control, trigger, or scope node |
| ou | Synthetic control, trigger, or scope node |
| ov | Synthetic control, trigger, or scope node |
| ow | Synthetic control, trigger, or scope node |
| ox | Synthetic control, trigger, or scope node |
| oy | Synthetic control, trigger, or scope node |
| oz | Synthetic control, trigger, or scope node |
| pa | Synthetic control, trigger, or scope node |
| pb | Synthetic control, trigger, or scope node |
| pc | Synthetic control, trigger, or scope node |
| pd | Synthetic control, trigger, or scope node |
| pe | Synthetic control, trigger, or scope node |
