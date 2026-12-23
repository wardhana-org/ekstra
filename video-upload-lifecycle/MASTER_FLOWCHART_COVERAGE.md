# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant declarations become actor names; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `ede2dca4d743fe3f0e22c8f48226de33112b14ee288e804a1d3e692cbb7fe7dd`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 50 | 9 | 27 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 5 | 21 |
| E | 66 | 9 | 44 |
| F | 12 | 3 | 10 |
| G | 30 | 12 | 21 |
| H | 31 | 7 | 19 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 65 | 11 | 54 |
| L | 37 | 8 | 26 |

Total: **718 source statements represented**, **718 checked**, **0 omitted**. Flowchart: **382 nodes**, **473 edges**. **85 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions) and the later [initialization-fencing contract](README.md#initialization-ownership-and-history). The other seven findings from that later audit remain open.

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
| hn | L440, L441, L443, L445, L446, L447 |
| ho | L449, L451, L454, L456, L463, L578 |
| hp | L450 |
| hq | L452, L453 |
| hr | L455 |
| hs | L457 |
| ht | L458, L460, L462 |
| hu | L459 |
| hv | L461 |
| hw | L464 |
| hx | L465 |
| hy | L467, L486, L577 |
| hz | Synthetic control, trigger, or scope node |
| ia | L468, L469 |
| ib | L471, L484 |
| ic | Synthetic control, trigger, or scope node |
| id | L472 |
| ie | L474, L476, L479, L483 |
| if | L475 |
| ig | L477, L478 |
| ih | L480, L481, L482 |
| ii | L485 |
| ij | L487 |
| ik | L488, L489, L490, L491 |
| il | L492, L494, L495 |
| im | L497, L508, L576 |
| in | L498, L499 |
| io | L501, L504, L507 |
| ip | L502, L503 |
| iq | L505, L506 |
| ir | L509, L510 |
| is | L512 |
| it | L514, L515, L516, L517 |
| iu | L518, L519, L521 |
| iv | L523, L532 |
| iw | Synthetic control, trigger, or scope node |
| ix | L524 |
| iy | L526, L528, L531 |
| iz | L527 |
| ja | L529, L530 |
| jb | L534, L535, L536, L538 |
| jc | L540, L554, L575 |
| jd | L541, L543, L544 |
| je | L546, L549, L553 |
| jf | L547 |
| jg | L548 |
| jh | L550, L551, L552 |
| ji | L555, L556 |
| jj | L558, L563, L567, L571, L574 |
| jk | L559, L560, L561, L562 |
| jl | L564 |
| jm | L565, L566 |
| jn | L568, L569, L570 |
| jo | L572, L573 |
| jp | L580 |
| jq | L582, L588 |
| jr | Synthetic control, trigger, or scope node |
| js | L583, L584, L585, L586 |
| jt | L587 |
| ju | L590, L592, L594 |
| jv | L591 |
| jw | L593 |
| jx | L596 |
| jy | L598, L615 |
| jz | Synthetic control, trigger, or scope node |
| ka | L599, L600, L601, L602 |
| kb | L604, L606, L608, L610, L614 |
| kc | L605 |
| kd | L607 |
| ke | L609 |
| kf | L611, L612 |
| kg | L613 |
| kh | L617 |
| ki | L619, L620, L621 |
| kj | L623, L670 |
| kk | Synthetic control, trigger, or scope node |
| kl | L624, L625 |
| km | L626, L628, L669 |
| kn | L627 |
| ko | L629, L642, L668 |
| kp | L630, L631 |
| kq | L633, L636, L638, L641 |
| kr | L634, L635 |
| ks | L637 |
| kt | L639 |
| ku | L640 |
| kv | L643, L644 |
| kw | L646, L648, L651, L667 |
| kx | L647 |
| ky | L649 |
| kz | L650 |
| la | L652 |
| lb | L653 |
| lc | L654, L664, L666 |
| ld | L655, L661 |
| le | Synthetic control, trigger, or scope node |
| lf | L656, L657, L658, L659 |
| lg | L660 |
| lh | L663 |
| li | L665 |
| lj | L671 |
| lk | L673, L674 |
| ll | L676, L753 |
| lm | Synthetic control, trigger, or scope node |
| ln | L677 |
| lo | L678, L680, L683, L752 |
| lp | L679 |
| lq | L681, L682 |
| lr | L684, L685, L686, L687 |
| ls | L688, L700, L702, L747, L750 |
| lt | L689 |
| lu | L690, L693, L697, L699 |
| lv | L691, L692 |
| lw | L694, L695, L696 |
| lx | L698 |
| ly | L701 |
| lz | L703, L704 |
| ma | L705, L731, L744, L746 |
| mb | L706 |
| mc | L707, L709, L730 |
| md | L708 |
| me | L710 |
| mf | L711, L713, L729 |
| mg | L712 |
| mh | L714, L715, L716, L717 |
| mi | L718 |
| mj | L719, L722, L726, L728 |
| mk | L720 |
| ml | L721 |
| mm | L723, L724, L725 |
| mn | L727 |
| mo | L732, L733 |
| mp | L734, L737, L741, L743 |
| mq | L735 |
| mr | L736 |
| ms | L738, L739, L740 |
| mt | L742 |
| mu | L745 |
| mv | L748, L749 |
| mw | L751 |
| mx | L755 |
| my | L757, L758 |
| mz | L760, L772 |
| na | Synthetic control, trigger, or scope node |
| nb | L761, L762 |
| nc | L763, L766, L769, L771 |
| nd | L764, L765 |
| ne | L767, L768 |
| nf | L770 |
| ng | L774, L775, L776 |
| nh | L778, L794 |
| ni | Synthetic control, trigger, or scope node |
| nj | L779 |
| nk | L780, L791, L793 |
| nl | L781, L782, L783, L784 |
| nm | L786, L788, L790 |
| nn | L787 |
| no | L789 |
| np | L792 |
| nq | L796, L797, L798 |
| nr | L800, L823 |
| ns | Synthetic control, trigger, or scope node |
| nt | L801 |
| nu | L802, L804, L822 |
| nv | L803 |
| nw | L805, L808, L811, L814 |
| nx | L806, L807 |
| ny | L809, L810 |
| nz | L812, L813 |
| oa | L815 |
| ob | L816, L819, L821 |
| oc | L817, L818 |
| od | L820 |
| oe | L825, L826, L827, L828 |
| of | L830, L831, L833, L834, L836 |
| og | Synthetic control, trigger, or scope node |
| oh | Synthetic control, trigger, or scope node |
| oi | Synthetic control, trigger, or scope node |
| oj | Synthetic control, trigger, or scope node |
| ok | Synthetic control, trigger, or scope node |
| ol | Synthetic control, trigger, or scope node |
| om | Synthetic control, trigger, or scope node |
| on | Synthetic control, trigger, or scope node |
| oo | Synthetic control, trigger, or scope node |
| op | Synthetic control, trigger, or scope node |
| oq | Synthetic control, trigger, or scope node |
| or | Synthetic control, trigger, or scope node |
