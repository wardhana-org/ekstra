# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

MinIO is the intended provider; its distribution, versions, deployment and guarantees remain unverified. The [four follow-up findings](README.md#open-follow-up-audit) remain open.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies follow-up finding 1's control, not a verified MinIO mechanism. Qualification is pending. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation/database tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation/database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; MinIO qualification/runtime tests are pending. Absence alone never proves multipart cleanup complete.

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `c6047ce20f45c16812834fb0882aba7d397d37ef27c19b74bf252403b14b056a`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 54 | 10 | 27 |
| B | 16 | 5 | 13 |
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

Total: **744 source statements represented**, **744 checked**, **0 omitted**. Flowchart: **402 nodes**, **493 edges**. **80 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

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
| ca | L137, L174 |
| cb | Synthetic control, trigger, or scope node |
| cc | L138, L139, L141, L142, L143 |
| cd | L145, L147, L149, L151, L173 |
| ce | L146 |
| cf | L148 |
| cg | L150 |
| ch | L152, L153 |
| ci | L154 |
| cj | L156, L170 |
| ck | Synthetic control, trigger, or scope node |
| cl | L157 |
| cm | L159, L162, L166, L169 |
| cn | L160, L161 |
| co | L163, L164 |
| cp | L165 |
| cq | L167, L168 |
| cr | L172 |
| cs | L176 |
| ct | L178, L220 |
| cu | Synthetic control, trigger, or scope node |
| cv | L179 |
| cw | L181, L182, L183, L184 |
| cx | L185, L187 |
| cy | L189, L190, L192, L193, L194, L195 |
| cz | L197, L199, L219 |
| da | L198 |
| db | L200, L203 |
| dc | Synthetic control, trigger, or scope node |
| dd | L201, L202 |
| de | L205 |
| df | L206, L208 |
| dg | L210, L211, L212 |
| dh | L213 |
| di | L215, L218 |
| dj | Synthetic control, trigger, or scope node |
| dk | L216, L217 |
| dl | L222 |
| dm | L223 |
| dn | L225, L260 |
| do | Synthetic control, trigger, or scope node |
| dp | L226, L227, L228, L229 |
| dq | L231, L251, L254, L257 |
| dr | L232, L233, L234, L235 |
| ds | L237, L241, L245, L250 |
| dt | L238, L239 |
| du | L240 |
| dv | L242, L243 |
| dw | L244 |
| dx | L246, L247, L248 |
| dy | L249 |
| dz | L252 |
| ea | L253 |
| eb | L255 |
| ec | L256 |
| ed | L259 |
| ee | L262, L277 |
| ef | Synthetic control, trigger, or scope node |
| eg | L263, L264 |
| eh | L266, L276 |
| ei | Synthetic control, trigger, or scope node |
| ej | L267, L268 |
| ek | L270, L273, L275 |
| el | L271, L272 |
| em | L274 |
| en | L279 |
| eo | L281, L282, L283, L284, L285, L286 |
| ep | L288, L290, L292, L294, L296, L299, L407 |
| eq | L289 |
| er | L291 |
| es | L293 |
| et | L295 |
| eu | L297 |
| ev | L298 |
| ew | L300, L301 |
| ex | L303, L326, L402, L406 |
| ey | L304 |
| ez | L305, L317, L322, L325 |
| fa | L306 |
| fb | L307, L308 |
| fc | L309, L312, L316 |
| fd | L310 |
| fe | L311 |
| ff | L313, L314 |
| fg | L315 |
| fh | L318, L319, L320 |
| fi | L321 |
| fj | L323 |
| fk | L324 |
| fl | L327, L330 |
| fm | Synthetic control, trigger, or scope node |
| fn | L328, L329 |
| fo | L331, L334, L355, L401 |
| fp | L332 |
| fq | L333 |
| fr | L335, L336 |
| fs | L337, L346, L351, L354 |
| ft | L338, L339, L340 |
| fu | L341, L343, L345 |
| fv | L342 |
| fw | L344 |
| fx | L347, L348, L349 |
| fy | L350 |
| fz | L352 |
| ga | L353 |
| gb | L356 |
| gc | L357, L367, L400 |
| gd | L358, L359, L360 |
| ge | L361, L363, L366 |
| gf | L362 |
| gg | L364 |
| gh | L365 |
| gi | L368 |
| gj | L369, L372, L399 |
| gk | L370 |
| gl | L371 |
| gm | L373, L374, L375, L376 |
| gn | L377 |
| go | L378, L390, L395, L398 |
| gp | L379, L380, L381 |
| gq | L382, L385, L389 |
| gr | L383 |
| gs | L384 |
| gt | L386, L387 |
| gu | L388 |
| gv | L391, L392, L393 |
| gw | L394 |
| gx | L396 |
| gy | L397 |
| gz | L403, L404 |
| ha | L405 |
| hb | L409 |
| hc | L411, L438 |
| hd | Synthetic control, trigger, or scope node |
| he | L412, L413, L415, L416 |
| hf | L418, L428, L431, L434, L437 |
| hg | L419 |
| hh | L421 |
| hi | L423, L425, L427 |
| hj | L424 |
| hk | L426 |
| hl | L429, L430 |
| hm | L432, L433 |
| hn | L435, L436 |
| ho | L440 |
| hp | L442, L443, L444, L445, L446, L448, L449, L450 |
| hq | L452, L455, L457, L460, L462, L464, L471, L585 |
| hr | L453, L454 |
| hs | L456 |
| ht | L458, L459 |
| hu | L461 |
| hv | L463 |
| hw | L465 |
| hx | L466, L468, L470 |
| hy | L467 |
| hz | L469 |
| ia | L472 |
| ib | L474, L488, L575 |
| ic | Synthetic control, trigger, or scope node |
| id | L475 |
| ie | L476, L486 |
| if | Synthetic control, trigger, or scope node |
| ig | L477 |
| ih | L478, L480, L482, L485 |
| ii | L479 |
| ij | L481 |
| ik | L483, L484 |
| il | L487 |
| im | L489, L490, L491, L492 |
| in | L493, L494, L495, L496, L497, L498 |
| io | L500, L503, L554 |
| ip | L501, L502 |
| iq | L504 |
| ir | L506, L508, L553 |
| is | L507 |
| it | L509 |
| iu | L511, L512, L513, L514 |
| iv | L515, L516, L517 |
| iw | L519, L521, L552 |
| ix | L520 |
| iy | L522, L523 |
| iz | L524, L531 |
| ja | Synthetic control, trigger, or scope node |
| jb | L525 |
| jc | L526, L528, L530 |
| jd | L527 |
| je | L529 |
| jf | L532, L533, L534, L535 |
| jg | L537, L549, L551 |
| jh | L538, L539 |
| ji | L540, L542, L544, L546, L548 |
| jj | L541 |
| jk | L543 |
| jl | L545 |
| jm | L547 |
| jn | L550 |
| jo | L556, L572 |
| jp | Synthetic control, trigger, or scope node |
| jq | L557, L558 |
| jr | L559, L561, L563, L565, L567, L569, L571 |
| js | L560 |
| jt | L562 |
| ju | L564 |
| jv | L566 |
| jw | L568 |
| jx | L570 |
| jy | L573, L574 |
| jz | L577 |
| ka | L578, L580, L582, L584 |
| kb | L579 |
| kc | L581 |
| kd | L583 |
| ke | L587 |
| kf | L589, L595 |
| kg | Synthetic control, trigger, or scope node |
| kh | L590, L591, L592, L593 |
| ki | L594 |
| kj | L597, L599, L601 |
| kk | L598 |
| kl | L600 |
| km | L603 |
| kn | L605, L622 |
| ko | Synthetic control, trigger, or scope node |
| kp | L606, L607, L608, L609 |
| kq | L611, L613, L615, L617, L621 |
| kr | L612 |
| ks | L614 |
| kt | L616 |
| ku | L618, L619 |
| kv | L620 |
| kw | L624 |
| kx | L626, L627, L628 |
| ky | L630, L677 |
| kz | Synthetic control, trigger, or scope node |
| la | L631, L632 |
| lb | L633, L635, L676 |
| lc | L634 |
| ld | L636, L649, L675 |
| le | L637, L638 |
| lf | L640, L643, L645, L648 |
| lg | L641, L642 |
| lh | L644 |
| li | L646 |
| lj | L647 |
| lk | L650, L651 |
| ll | L653, L655, L658, L674 |
| lm | L654 |
| ln | L656 |
| lo | L657 |
| lp | L659 |
| lq | L660 |
| lr | L661, L671, L673 |
| ls | L662, L668 |
| lt | Synthetic control, trigger, or scope node |
| lu | L663, L664, L665, L666 |
| lv | L667 |
| lw | L670 |
| lx | L672 |
| ly | L678 |
| lz | L680, L681 |
| ma | L683, L767 |
| mb | Synthetic control, trigger, or scope node |
| mc | L684 |
| md | L685, L687, L690, L766 |
| me | L686 |
| mf | L688, L689 |
| mg | L691, L692, L693, L694 |
| mh | L695, L707, L709, L761, L764 |
| mi | L696 |
| mj | L697, L700, L704, L706 |
| mk | L698, L699 |
| ml | L701, L702, L703 |
| mm | L705 |
| mn | L708 |
| mo | L710, L711 |
| mp | L712, L745, L758, L760 |
| mq | L713 |
| mr | L714, L723, L744 |
| ms | L715, L716, L717 |
| mt | L718, L720, L722 |
| mu | L719 |
| mv | L721 |
| mw | L724 |
| mx | L725, L727, L743 |
| my | L726 |
| mz | L728, L729, L730, L731 |
| na | L732 |
| nb | L733, L736, L740, L742 |
| nc | L734 |
| nd | L735 |
| ne | L737, L738, L739 |
| nf | L741 |
| ng | L746, L747 |
| nh | L748, L751, L755, L757 |
| ni | L749 |
| nj | L750 |
| nk | L752, L753, L754 |
| nl | L756 |
| nm | L759 |
| nn | L762, L763 |
| no | L765 |
| np | L769 |
| nq | L771, L772 |
| nr | L774, L786 |
| ns | Synthetic control, trigger, or scope node |
| nt | L775, L776 |
| nu | L777, L780, L783, L785 |
| nv | L778, L779 |
| nw | L781, L782 |
| nx | L784 |
| ny | L788 |
| nz | L789, L790, L791 |
| oa | L793, L809 |
| ob | Synthetic control, trigger, or scope node |
| oc | L794 |
| od | L795, L806, L808 |
| oe | L796, L797, L798, L799 |
| of | L801, L803, L805 |
| og | L802 |
| oh | L804 |
| oi | L807 |
| oj | L811, L812, L813 |
| ok | L815, L838 |
| ol | Synthetic control, trigger, or scope node |
| om | L816 |
| on | L817, L819, L837 |
| oo | L818 |
| op | L820, L823, L826, L829 |
| oq | L821, L822 |
| or | L824, L825 |
| os | L827, L828 |
| ot | L830 |
| ou | L831, L834, L836 |
| ov | L832, L833 |
| ow | L835 |
| ox | L840, L841, L842, L843 |
| oy | L844, L846, L847, L849, L850, L852 |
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
