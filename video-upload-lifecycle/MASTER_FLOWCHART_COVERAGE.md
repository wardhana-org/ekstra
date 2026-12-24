# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `eac662cfcc6b0c69a9e2fac899d4b7c390b834c3c1c78860670619d8514ad17b`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 50 | 9 | 27 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 5 | 21 |
| E | 66 | 9 | 44 |
| F | 12 | 3 | 10 |
| G | 27 | 10 | 22 |
| H | 34 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 65 | 11 | 54 |
| L | 37 | 9 | 26 |

Total: **727 source statements represented**, **727 checked**, **0 omitted**. Flowchart: **396 nodes**, **487 edges**. **77 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), and finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract). Original findings 5–8 remain open.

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
| ho | L449, L452, L454, L457, L459, L461, L468, L576 |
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
| hz | L471, L485, L566 |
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
| jw | L564, L565 |
| jx | L568 |
| jy | L569, L571, L573, L575 |
| jz | L570 |
| ka | L572 |
| kb | L574 |
| kc | L578 |
| kd | L580, L586 |
| ke | Synthetic control, trigger, or scope node |
| kf | L581, L582, L583, L584 |
| kg | L585 |
| kh | L588, L590, L592 |
| ki | L589 |
| kj | L591 |
| kk | L594 |
| kl | L596, L613 |
| km | Synthetic control, trigger, or scope node |
| kn | L597, L598, L599, L600 |
| ko | L602, L604, L606, L608, L612 |
| kp | L603 |
| kq | L605 |
| kr | L607 |
| ks | L609, L610 |
| kt | L611 |
| ku | L615 |
| kv | L617, L618, L619 |
| kw | L621, L668 |
| kx | Synthetic control, trigger, or scope node |
| ky | L622, L623 |
| kz | L624, L626, L667 |
| la | L625 |
| lb | L627, L640, L666 |
| lc | L628, L629 |
| ld | L631, L634, L636, L639 |
| le | L632, L633 |
| lf | L635 |
| lg | L637 |
| lh | L638 |
| li | L641, L642 |
| lj | L644, L646, L649, L665 |
| lk | L645 |
| ll | L647 |
| lm | L648 |
| ln | L650 |
| lo | L651 |
| lp | L652, L662, L664 |
| lq | L653, L659 |
| lr | Synthetic control, trigger, or scope node |
| ls | L654, L655, L656, L657 |
| lt | L658 |
| lu | L661 |
| lv | L663 |
| lw | L669 |
| lx | L671, L672 |
| ly | L674, L751 |
| lz | Synthetic control, trigger, or scope node |
| ma | L675 |
| mb | L676, L678, L681, L750 |
| mc | L677 |
| md | L679, L680 |
| me | L682, L683, L684, L685 |
| mf | L686, L698, L700, L745, L748 |
| mg | L687 |
| mh | L688, L691, L695, L697 |
| mi | L689, L690 |
| mj | L692, L693, L694 |
| mk | L696 |
| ml | L699 |
| mm | L701, L702 |
| mn | L703, L729, L742, L744 |
| mo | L704 |
| mp | L705, L707, L728 |
| mq | L706 |
| mr | L708 |
| ms | L709, L711, L727 |
| mt | L710 |
| mu | L712, L713, L714, L715 |
| mv | L716 |
| mw | L717, L720, L724, L726 |
| mx | L718 |
| my | L719 |
| mz | L721, L722, L723 |
| na | L725 |
| nb | L730, L731 |
| nc | L732, L735, L739, L741 |
| nd | L733 |
| ne | L734 |
| nf | L736, L737, L738 |
| ng | L740 |
| nh | L743 |
| ni | L746, L747 |
| nj | L749 |
| nk | L753 |
| nl | L755, L756 |
| nm | L758, L770 |
| nn | Synthetic control, trigger, or scope node |
| no | L759, L760 |
| np | L761, L764, L767, L769 |
| nq | L762, L763 |
| nr | L765, L766 |
| ns | L768 |
| nt | L772 |
| nu | L773, L774, L775 |
| nv | L777, L793 |
| nw | Synthetic control, trigger, or scope node |
| nx | L778 |
| ny | L779, L790, L792 |
| nz | L780, L781, L782, L783 |
| oa | L785, L787, L789 |
| ob | L786 |
| oc | L788 |
| od | L791 |
| oe | L795, L796, L797 |
| of | L799, L822 |
| og | Synthetic control, trigger, or scope node |
| oh | L800 |
| oi | L801, L803, L821 |
| oj | L802 |
| ok | L804, L807, L810, L813 |
| ol | L805, L806 |
| om | L808, L809 |
| on | L811, L812 |
| oo | L814 |
| op | L815, L818, L820 |
| oq | L816, L817 |
| or | L819 |
| os | L824, L825, L826, L827 |
| ot | L829, L830, L832, L833, L835 |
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
| pf | Synthetic control, trigger, or scope node |
