# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `3f55b7ba2e81c2a9fcd6d58e801f74e3f407f6f6820e4845036abc75dce3c40c`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 50 | 9 | 27 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 6 | 21 |
| E | 70 | 9 | 47 |
| F | 12 | 3 | 10 |
| G | 30 | 11 | 22 |
| H | 36 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 69 | 11 | 57 |
| L | 38 | 9 | 26 |

Total: **749 source statements represented**, **749 checked**, **0 omitted**. Flowchart: **403 nodes**, **497 edges**. **80 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), and finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract). Original finding 8 remains open.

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
| aj | L33, L34, L36, L37, L38 |
| ak | L40, L42, L128 |
| al | L41 |
| am | L43 |
| an | L45, L47, L127 |
| ao | L46 |
| ap | L48, L49, L50 |
| aq | L52, L55, L58, L61, L126 |
| ar | L53 |
| as | L54 |
| at | L56 |
| au | L57 |
| av | L59 |
| aw | L60 |
| ax | L62, L63, L64, L65, L66 |
| ay | L67, L68, L69, L71, L72 |
| az | L74, L78, L82, L125 |
| ba | L75, L76 |
| bb | L77 |
| bc | L79, L80 |
| bd | L81 |
| be | L83, L85 |
| bf | L87, L90, L94, L124 |
| bg | L88 |
| bh | L89 |
| bi | L91, L92 |
| bj | L93 |
| bk | L95, L96 |
| bl | L98, L101, L104, L118, L123 |
| bm | L99 |
| bn | L100 |
| bo | L102 |
| bp | L103 |
| bq | L105, L106, L107 |
| br | L109, L112, L115 |
| bs | L110, L111 |
| bt | L113, L114 |
| bu | L117 |
| bv | L119, L120, L121 |
| bw | L122 |
| bx | L130 |
| by | L132, L168 |
| bz | Synthetic control, trigger, or scope node |
| ca | L133, L134, L136, L137, L138 |
| cb | L140, L142, L144, L146, L167 |
| cc | L141 |
| cd | L143 |
| ce | L145 |
| cf | L147 |
| cg | L148 |
| ch | L150, L164 |
| ci | Synthetic control, trigger, or scope node |
| cj | L151 |
| ck | L153, L156, L160, L163 |
| cl | L154, L155 |
| cm | L157, L158 |
| cn | L159 |
| co | L161, L162 |
| cp | L166 |
| cq | L170 |
| cr | L172, L214 |
| cs | Synthetic control, trigger, or scope node |
| ct | L173 |
| cu | L175, L176, L177, L178 |
| cv | L179, L181 |
| cw | L183, L184, L186, L187, L188, L189 |
| cx | L191, L193, L213 |
| cy | L192 |
| cz | L194, L197 |
| da | Synthetic control, trigger, or scope node |
| db | L195, L196 |
| dc | L199 |
| dd | L200, L202 |
| de | L204, L205, L206 |
| df | L207 |
| dg | L209, L212 |
| dh | Synthetic control, trigger, or scope node |
| di | L210, L211 |
| dj | L216 |
| dk | L217 |
| dl | L219, L254 |
| dm | Synthetic control, trigger, or scope node |
| dn | L220, L221, L222, L223 |
| do | L225, L245, L248, L251 |
| dp | L226, L227, L228, L229 |
| dq | L231, L235, L239, L244 |
| dr | L232, L233 |
| ds | L234 |
| dt | L236, L237 |
| du | L238 |
| dv | L240, L241, L242 |
| dw | L243 |
| dx | L246 |
| dy | L247 |
| dz | L249 |
| ea | L250 |
| eb | L253 |
| ec | L256, L284 |
| ed | Synthetic control, trigger, or scope node |
| ee | L257, L258 |
| ef | L260, L283 |
| eg | Synthetic control, trigger, or scope node |
| eh | L261, L262 |
| ei | L264, L280, L282 |
| ej | L265, L266, L267, L268 |
| ek | L270, L273, L276, L279 |
| el | L271, L272 |
| em | L274, L275 |
| en | L277, L278 |
| eo | L281 |
| ep | L286 |
| eq | L288, L289, L290, L291, L292, L293 |
| er | L295, L297, L299, L301, L303, L306, L414 |
| es | L296 |
| et | L298 |
| eu | L300 |
| ev | L302 |
| ew | L304 |
| ex | L305 |
| ey | L307, L308 |
| ez | L310, L333, L409, L413 |
| fa | L311 |
| fb | L312, L324, L329, L332 |
| fc | L313 |
| fd | L314, L315 |
| fe | L316, L319, L323 |
| ff | L317 |
| fg | L318 |
| fh | L320, L321 |
| fi | L322 |
| fj | L325, L326, L327 |
| fk | L328 |
| fl | L330 |
| fm | L331 |
| fn | L334, L337 |
| fo | Synthetic control, trigger, or scope node |
| fp | L335, L336 |
| fq | L338, L341, L362, L408 |
| fr | L339 |
| fs | L340 |
| ft | L342, L343 |
| fu | L344, L353, L358, L361 |
| fv | L345, L346, L347 |
| fw | L348, L350, L352 |
| fx | L349 |
| fy | L351 |
| fz | L354, L355, L356 |
| ga | L357 |
| gb | L359 |
| gc | L360 |
| gd | L363 |
| ge | L364, L374, L407 |
| gf | L365, L366, L367 |
| gg | L368, L370, L373 |
| gh | L369 |
| gi | L371 |
| gj | L372 |
| gk | L375 |
| gl | L376, L379, L406 |
| gm | L377 |
| gn | L378 |
| go | L380, L381, L382, L383 |
| gp | L384 |
| gq | L385, L397, L402, L405 |
| gr | L386, L387, L388 |
| gs | L389, L392, L396 |
| gt | L390 |
| gu | L391 |
| gv | L393, L394 |
| gw | L395 |
| gx | L398, L399, L400 |
| gy | L401 |
| gz | L403 |
| ha | L404 |
| hb | L410, L411 |
| hc | L412 |
| hd | L416 |
| he | L418, L445 |
| hf | Synthetic control, trigger, or scope node |
| hg | L419, L420, L422, L423 |
| hh | L425, L435, L438, L441, L444 |
| hi | L426 |
| hj | L428 |
| hk | L430, L432, L434 |
| hl | L431 |
| hm | L433 |
| hn | L436, L437 |
| ho | L439, L440 |
| hp | L442, L443 |
| hq | L447 |
| hr | L449, L450, L451, L452, L453, L455, L456, L457 |
| hs | L459, L462, L464, L467, L469, L471, L478, L591 |
| ht | L460, L461 |
| hu | L463 |
| hv | L465, L466 |
| hw | L468 |
| hx | L470 |
| hy | L472 |
| hz | L473, L475, L477 |
| ia | L474 |
| ib | L476 |
| ic | L479 |
| id | L481, L495, L581 |
| ie | Synthetic control, trigger, or scope node |
| if | L482 |
| ig | L483, L493 |
| ih | Synthetic control, trigger, or scope node |
| ii | L484 |
| ij | L485, L487, L489, L492 |
| ik | L486 |
| il | L488 |
| im | L490, L491 |
| in | L494 |
| io | L496, L497, L498, L499 |
| ip | L500, L501, L502, L503, L504, L505 |
| iq | L507, L510, L560 |
| ir | L508, L509 |
| is | L511 |
| it | L513, L515, L559 |
| iu | L514 |
| iv | L516 |
| iw | L518, L519, L520, L521 |
| ix | L522, L523, L524 |
| iy | L526, L528, L558 |
| iz | L527 |
| ja | L529 |
| jb | L530, L537 |
| jc | Synthetic control, trigger, or scope node |
| jd | L531 |
| je | L532, L534, L536 |
| jf | L533 |
| jg | L535 |
| jh | L538, L539, L540, L541 |
| ji | L543, L555, L557 |
| jj | L544, L545 |
| jk | L546, L548, L550, L552, L554 |
| jl | L547 |
| jm | L549 |
| jn | L551 |
| jo | L553 |
| jp | L556 |
| jq | L562, L578 |
| jr | Synthetic control, trigger, or scope node |
| js | L563, L564 |
| jt | L565, L567, L569, L571, L573, L575, L577 |
| ju | L566 |
| jv | L568 |
| jw | L570 |
| jx | L572 |
| jy | L574 |
| jz | L576 |
| ka | L579, L580 |
| kb | L583 |
| kc | L584, L586, L588, L590 |
| kd | L585 |
| ke | L587 |
| kf | L589 |
| kg | L593 |
| kh | L595, L601 |
| ki | Synthetic control, trigger, or scope node |
| kj | L596, L597, L598, L599 |
| kk | L600 |
| kl | L603, L605, L607 |
| km | L604 |
| kn | L606 |
| ko | L609 |
| kp | L611, L628 |
| kq | Synthetic control, trigger, or scope node |
| kr | L612, L613, L614, L615 |
| ks | L617, L619, L621, L623, L627 |
| kt | L618 |
| ku | L620 |
| kv | L622 |
| kw | L624, L625 |
| kx | L626 |
| ky | L630 |
| kz | L632, L633, L634 |
| la | L636, L683 |
| lb | Synthetic control, trigger, or scope node |
| lc | L637, L638 |
| ld | L639, L641, L682 |
| le | L640 |
| lf | L642, L655, L681 |
| lg | L643, L644 |
| lh | L646, L649, L651, L654 |
| li | L647, L648 |
| lj | L650 |
| lk | L652 |
| ll | L653 |
| lm | L656, L657 |
| ln | L659, L661, L664, L680 |
| lo | L660 |
| lp | L662 |
| lq | L663 |
| lr | L665 |
| ls | L666 |
| lt | L667, L677, L679 |
| lu | L668, L674 |
| lv | Synthetic control, trigger, or scope node |
| lw | L669, L670, L671, L672 |
| lx | L673 |
| ly | L676 |
| lz | L678 |
| ma | L684 |
| mb | L686, L687 |
| mc | L689, L773 |
| md | Synthetic control, trigger, or scope node |
| me | L690 |
| mf | L691, L693, L696, L772 |
| mg | L692 |
| mh | L694, L695 |
| mi | L697, L698, L699, L700 |
| mj | L701, L713, L715, L767, L770 |
| mk | L702 |
| ml | L703, L706, L710, L712 |
| mm | L704, L705 |
| mn | L707, L708, L709 |
| mo | L711 |
| mp | L714 |
| mq | L716, L717 |
| mr | L718, L751, L764, L766 |
| ms | L719 |
| mt | L720, L729, L750 |
| mu | L721, L722, L723 |
| mv | L724, L726, L728 |
| mw | L725 |
| mx | L727 |
| my | L730 |
| mz | L731, L733, L749 |
| na | L732 |
| nb | L734, L735, L736, L737 |
| nc | L738 |
| nd | L739, L742, L746, L748 |
| ne | L740 |
| nf | L741 |
| ng | L743, L744, L745 |
| nh | L747 |
| ni | L752, L753 |
| nj | L754, L757, L761, L763 |
| nk | L755 |
| nl | L756 |
| nm | L758, L759, L760 |
| nn | L762 |
| no | L765 |
| np | L768, L769 |
| nq | L771 |
| nr | L775 |
| ns | L777, L778 |
| nt | L780, L792 |
| nu | Synthetic control, trigger, or scope node |
| nv | L781, L782 |
| nw | L783, L786, L789, L791 |
| nx | L784, L785 |
| ny | L787, L788 |
| nz | L790 |
| oa | L794 |
| ob | L795, L796, L797 |
| oc | L799, L815 |
| od | Synthetic control, trigger, or scope node |
| oe | L800 |
| of | L801, L812, L814 |
| og | L802, L803, L804, L805 |
| oh | L807, L809, L811 |
| oi | L808 |
| oj | L810 |
| ok | L813 |
| ol | L817, L818, L819 |
| om | L821, L844 |
| on | Synthetic control, trigger, or scope node |
| oo | L822 |
| op | L823, L825, L843 |
| oq | L824 |
| or | L826, L829, L832, L835 |
| os | L827, L828 |
| ot | L830, L831 |
| ou | L833, L834 |
| ov | L836 |
| ow | L837, L840, L842 |
| ox | L838, L839 |
| oy | L841 |
| oz | L846, L847, L848, L849 |
| pa | L850, L852, L853, L855, L856, L858 |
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
| pm | Synthetic control, trigger, or scope node |
