# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `ffca06c94c1be7bae033603a910af2aebebc29cfab648cb9c8dcd6a2e0179cb3`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 50 | 9 | 27 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 5 | 21 |
| E | 70 | 9 | 47 |
| F | 12 | 3 | 10 |
| G | 30 | 11 | 22 |
| H | 36 | 2 | 33 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 69 | 11 | 57 |
| L | 37 | 9 | 26 |

Total: **747 source statements represented**, **747 checked**, **0 omitted**. Flowchart: **402 nodes**, **495 edges**. **80 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), and finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract). Original findings 7–8 remain open.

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
| dk | L218, L253 |
| dl | Synthetic control, trigger, or scope node |
| dm | L219, L220, L221, L222 |
| dn | L224, L244, L247, L250 |
| do | L225, L226, L227, L228 |
| dp | L230, L234, L238, L243 |
| dq | L231, L232 |
| dr | L233 |
| ds | L235, L236 |
| dt | L237 |
| du | L239, L240, L241 |
| dv | L242 |
| dw | L245 |
| dx | L246 |
| dy | L248 |
| dz | L249 |
| ea | L252 |
| eb | L255, L283 |
| ec | Synthetic control, trigger, or scope node |
| ed | L256, L257 |
| ee | L259, L282 |
| ef | Synthetic control, trigger, or scope node |
| eg | L260, L261 |
| eh | L263, L279, L281 |
| ei | L264, L265, L266, L267 |
| ej | L269, L272, L275, L278 |
| ek | L270, L271 |
| el | L273, L274 |
| em | L276, L277 |
| en | L280 |
| eo | L285 |
| ep | L287, L288, L289, L290, L291, L292 |
| eq | L294, L296, L298, L300, L302, L305, L413 |
| er | L295 |
| es | L297 |
| et | L299 |
| eu | L301 |
| ev | L303 |
| ew | L304 |
| ex | L306, L307 |
| ey | L309, L332, L408, L412 |
| ez | L310 |
| fa | L311, L323, L328, L331 |
| fb | L312 |
| fc | L313, L314 |
| fd | L315, L318, L322 |
| fe | L316 |
| ff | L317 |
| fg | L319, L320 |
| fh | L321 |
| fi | L324, L325, L326 |
| fj | L327 |
| fk | L329 |
| fl | L330 |
| fm | L333, L336 |
| fn | Synthetic control, trigger, or scope node |
| fo | L334, L335 |
| fp | L337, L340, L361, L407 |
| fq | L338 |
| fr | L339 |
| fs | L341, L342 |
| ft | L343, L352, L357, L360 |
| fu | L344, L345, L346 |
| fv | L347, L349, L351 |
| fw | L348 |
| fx | L350 |
| fy | L353, L354, L355 |
| fz | L356 |
| ga | L358 |
| gb | L359 |
| gc | L362 |
| gd | L363, L373, L406 |
| ge | L364, L365, L366 |
| gf | L367, L369, L372 |
| gg | L368 |
| gh | L370 |
| gi | L371 |
| gj | L374 |
| gk | L375, L378, L405 |
| gl | L376 |
| gm | L377 |
| gn | L379, L380, L381, L382 |
| go | L383 |
| gp | L384, L396, L401, L404 |
| gq | L385, L386, L387 |
| gr | L388, L391, L395 |
| gs | L389 |
| gt | L390 |
| gu | L392, L393 |
| gv | L394 |
| gw | L397, L398, L399 |
| gx | L400 |
| gy | L402 |
| gz | L403 |
| ha | L409, L410 |
| hb | L411 |
| hc | L415 |
| hd | L417, L444 |
| he | Synthetic control, trigger, or scope node |
| hf | L418, L419, L421, L422 |
| hg | L424, L434, L437, L440, L443 |
| hh | L425 |
| hi | L427 |
| hj | L429, L431, L433 |
| hk | L430 |
| hl | L432 |
| hm | L435, L436 |
| hn | L438, L439 |
| ho | L441, L442 |
| hp | L446 |
| hq | L448, L449, L450, L451, L452, L454, L455, L456 |
| hr | L458, L461, L463, L466, L468, L470, L477, L590 |
| hs | L459, L460 |
| ht | L462 |
| hu | L464, L465 |
| hv | L467 |
| hw | L469 |
| hx | L471 |
| hy | L472, L474, L476 |
| hz | L473 |
| ia | L475 |
| ib | L478 |
| ic | L480, L494, L580 |
| id | Synthetic control, trigger, or scope node |
| ie | L481 |
| if | L482, L492 |
| ig | Synthetic control, trigger, or scope node |
| ih | L483 |
| ii | L484, L486, L488, L491 |
| ij | L485 |
| ik | L487 |
| il | L489, L490 |
| im | L493 |
| in | L495, L496, L497, L498 |
| io | L499, L500, L501, L502, L503, L504 |
| ip | L506, L509, L559 |
| iq | L507, L508 |
| ir | L510 |
| is | L512, L514, L558 |
| it | L513 |
| iu | L515 |
| iv | L517, L518, L519, L520 |
| iw | L521, L522, L523 |
| ix | L525, L527, L557 |
| iy | L526 |
| iz | L528 |
| ja | L529, L536 |
| jb | Synthetic control, trigger, or scope node |
| jc | L530 |
| jd | L531, L533, L535 |
| je | L532 |
| jf | L534 |
| jg | L537, L538, L539, L540 |
| jh | L542, L554, L556 |
| ji | L543, L544 |
| jj | L545, L547, L549, L551, L553 |
| jk | L546 |
| jl | L548 |
| jm | L550 |
| jn | L552 |
| jo | L555 |
| jp | L561, L577 |
| jq | Synthetic control, trigger, or scope node |
| jr | L562, L563 |
| js | L564, L566, L568, L570, L572, L574, L576 |
| jt | L565 |
| ju | L567 |
| jv | L569 |
| jw | L571 |
| jx | L573 |
| jy | L575 |
| jz | L578, L579 |
| ka | L582 |
| kb | L583, L585, L587, L589 |
| kc | L584 |
| kd | L586 |
| ke | L588 |
| kf | L592 |
| kg | L594, L600 |
| kh | Synthetic control, trigger, or scope node |
| ki | L595, L596, L597, L598 |
| kj | L599 |
| kk | L602, L604, L606 |
| kl | L603 |
| km | L605 |
| kn | L608 |
| ko | L610, L627 |
| kp | Synthetic control, trigger, or scope node |
| kq | L611, L612, L613, L614 |
| kr | L616, L618, L620, L622, L626 |
| ks | L617 |
| kt | L619 |
| ku | L621 |
| kv | L623, L624 |
| kw | L625 |
| kx | L629 |
| ky | L631, L632, L633 |
| kz | L635, L682 |
| la | Synthetic control, trigger, or scope node |
| lb | L636, L637 |
| lc | L638, L640, L681 |
| ld | L639 |
| le | L641, L654, L680 |
| lf | L642, L643 |
| lg | L645, L648, L650, L653 |
| lh | L646, L647 |
| li | L649 |
| lj | L651 |
| lk | L652 |
| ll | L655, L656 |
| lm | L658, L660, L663, L679 |
| ln | L659 |
| lo | L661 |
| lp | L662 |
| lq | L664 |
| lr | L665 |
| ls | L666, L676, L678 |
| lt | L667, L673 |
| lu | Synthetic control, trigger, or scope node |
| lv | L668, L669, L670, L671 |
| lw | L672 |
| lx | L675 |
| ly | L677 |
| lz | L683 |
| ma | L685, L686 |
| mb | L688, L772 |
| mc | Synthetic control, trigger, or scope node |
| md | L689 |
| me | L690, L692, L695, L771 |
| mf | L691 |
| mg | L693, L694 |
| mh | L696, L697, L698, L699 |
| mi | L700, L712, L714, L766, L769 |
| mj | L701 |
| mk | L702, L705, L709, L711 |
| ml | L703, L704 |
| mm | L706, L707, L708 |
| mn | L710 |
| mo | L713 |
| mp | L715, L716 |
| mq | L717, L750, L763, L765 |
| mr | L718 |
| ms | L719, L728, L749 |
| mt | L720, L721, L722 |
| mu | L723, L725, L727 |
| mv | L724 |
| mw | L726 |
| mx | L729 |
| my | L730, L732, L748 |
| mz | L731 |
| na | L733, L734, L735, L736 |
| nb | L737 |
| nc | L738, L741, L745, L747 |
| nd | L739 |
| ne | L740 |
| nf | L742, L743, L744 |
| ng | L746 |
| nh | L751, L752 |
| ni | L753, L756, L760, L762 |
| nj | L754 |
| nk | L755 |
| nl | L757, L758, L759 |
| nm | L761 |
| nn | L764 |
| no | L767, L768 |
| np | L770 |
| nq | L774 |
| nr | L776, L777 |
| ns | L779, L791 |
| nt | Synthetic control, trigger, or scope node |
| nu | L780, L781 |
| nv | L782, L785, L788, L790 |
| nw | L783, L784 |
| nx | L786, L787 |
| ny | L789 |
| nz | L793 |
| oa | L794, L795, L796 |
| ob | L798, L814 |
| oc | Synthetic control, trigger, or scope node |
| od | L799 |
| oe | L800, L811, L813 |
| of | L801, L802, L803, L804 |
| og | L806, L808, L810 |
| oh | L807 |
| oi | L809 |
| oj | L812 |
| ok | L816, L817, L818 |
| ol | L820, L843 |
| om | Synthetic control, trigger, or scope node |
| on | L821 |
| oo | L822, L824, L842 |
| op | L823 |
| oq | L825, L828, L831, L834 |
| or | L826, L827 |
| os | L829, L830 |
| ot | L832, L833 |
| ou | L835 |
| ov | L836, L839, L841 |
| ow | L837, L838 |
| ox | L840 |
| oy | L845, L846, L847, L848 |
| oz | L850, L851, L853, L854, L856 |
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
