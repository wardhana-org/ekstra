# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

MinIO is the intended provider; its distribution, versions, deployment and guarantees remain unverified. The [four follow-up findings](README.md#open-follow-up-audit) remain open.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies follow-up finding 1's control, not a verified MinIO mechanism. Qualification is pending; findings 2–4 are unchanged.

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `1cf6f91e07b34c75ef97c3643bb215c450ca67f026d3d0ffa5475e987317713f`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 54 | 10 | 27 |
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

Total: **754 source statements represented**, **754 checked**, **0 omitted**. Flowchart: **405 nodes**, **499 edges**. **81 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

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
| hu | L464, L467, L469, L472, L474, L476, L483, L596 |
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
| if | L486, L500, L586 |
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
| is | L512, L515, L565 |
| it | L513, L514 |
| iu | L516 |
| iv | L518, L520, L564 |
| iw | L519 |
| ix | L521 |
| iy | L523, L524, L525, L526 |
| iz | L527, L528, L529 |
| ja | L531, L533, L563 |
| jb | L532 |
| jc | L534 |
| jd | L535, L542 |
| je | Synthetic control, trigger, or scope node |
| jf | L536 |
| jg | L537, L539, L541 |
| jh | L538 |
| ji | L540 |
| jj | L543, L544, L545, L546 |
| jk | L548, L560, L562 |
| jl | L549, L550 |
| jm | L551, L553, L555, L557, L559 |
| jn | L552 |
| jo | L554 |
| jp | L556 |
| jq | L558 |
| jr | L561 |
| js | L567, L583 |
| jt | Synthetic control, trigger, or scope node |
| ju | L568, L569 |
| jv | L570, L572, L574, L576, L578, L580, L582 |
| jw | L571 |
| jx | L573 |
| jy | L575 |
| jz | L577 |
| ka | L579 |
| kb | L581 |
| kc | L584, L585 |
| kd | L588 |
| ke | L589, L591, L593, L595 |
| kf | L590 |
| kg | L592 |
| kh | L594 |
| ki | L598 |
| kj | L600, L606 |
| kk | Synthetic control, trigger, or scope node |
| kl | L601, L602, L603, L604 |
| km | L605 |
| kn | L608, L610, L612 |
| ko | L609 |
| kp | L611 |
| kq | L614 |
| kr | L616, L633 |
| ks | Synthetic control, trigger, or scope node |
| kt | L617, L618, L619, L620 |
| ku | L622, L624, L626, L628, L632 |
| kv | L623 |
| kw | L625 |
| kx | L627 |
| ky | L629, L630 |
| kz | L631 |
| la | L635 |
| lb | L637, L638, L639 |
| lc | L641, L688 |
| ld | Synthetic control, trigger, or scope node |
| le | L642, L643 |
| lf | L644, L646, L687 |
| lg | L645 |
| lh | L647, L660, L686 |
| li | L648, L649 |
| lj | L651, L654, L656, L659 |
| lk | L652, L653 |
| ll | L655 |
| lm | L657 |
| ln | L658 |
| lo | L661, L662 |
| lp | L664, L666, L669, L685 |
| lq | L665 |
| lr | L667 |
| ls | L668 |
| lt | L670 |
| lu | L671 |
| lv | L672, L682, L684 |
| lw | L673, L679 |
| lx | Synthetic control, trigger, or scope node |
| ly | L674, L675, L676, L677 |
| lz | L678 |
| ma | L681 |
| mb | L683 |
| mc | L689 |
| md | L691, L692 |
| me | L694, L778 |
| mf | Synthetic control, trigger, or scope node |
| mg | L695 |
| mh | L696, L698, L701, L777 |
| mi | L697 |
| mj | L699, L700 |
| mk | L702, L703, L704, L705 |
| ml | L706, L718, L720, L772, L775 |
| mm | L707 |
| mn | L708, L711, L715, L717 |
| mo | L709, L710 |
| mp | L712, L713, L714 |
| mq | L716 |
| mr | L719 |
| ms | L721, L722 |
| mt | L723, L756, L769, L771 |
| mu | L724 |
| mv | L725, L734, L755 |
| mw | L726, L727, L728 |
| mx | L729, L731, L733 |
| my | L730 |
| mz | L732 |
| na | L735 |
| nb | L736, L738, L754 |
| nc | L737 |
| nd | L739, L740, L741, L742 |
| ne | L743 |
| nf | L744, L747, L751, L753 |
| ng | L745 |
| nh | L746 |
| ni | L748, L749, L750 |
| nj | L752 |
| nk | L757, L758 |
| nl | L759, L762, L766, L768 |
| nm | L760 |
| nn | L761 |
| no | L763, L764, L765 |
| np | L767 |
| nq | L770 |
| nr | L773, L774 |
| ns | L776 |
| nt | L780 |
| nu | L782, L783 |
| nv | L785, L797 |
| nw | Synthetic control, trigger, or scope node |
| nx | L786, L787 |
| ny | L788, L791, L794, L796 |
| nz | L789, L790 |
| oa | L792, L793 |
| ob | L795 |
| oc | L799 |
| od | L800, L801, L802 |
| oe | L804, L820 |
| of | Synthetic control, trigger, or scope node |
| og | L805 |
| oh | L806, L817, L819 |
| oi | L807, L808, L809, L810 |
| oj | L812, L814, L816 |
| ok | L813 |
| ol | L815 |
| om | L818 |
| on | L822, L823, L824 |
| oo | L826, L849 |
| op | Synthetic control, trigger, or scope node |
| oq | L827 |
| or | L828, L830, L848 |
| os | L829 |
| ot | L831, L834, L837, L840 |
| ou | L832, L833 |
| ov | L835, L836 |
| ow | L838, L839 |
| ox | L841 |
| oy | L842, L845, L847 |
| oz | L843, L844 |
| pa | L846 |
| pb | L851, L852, L853, L854 |
| pc | L855, L857, L858, L860, L861, L863 |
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
