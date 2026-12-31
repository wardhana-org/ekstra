# Change-impact index

## Inputs

- Working: the behavior or contract being changed.
- Reference: only the cards selected below, then their current source and tests.

## Routing

| Changing | Open these cards |
| --- | --- |
| Password login, cookies, token/session rules | [Authentication](../objects/authentication.md), [login/renewal](../processes/login-and-session-renewal.md) |
| Expired-session or service-error behavior | [Login/renewal](../processes/login-and-session-renewal.md), [transport](../objects/backend-connection.md) |
| Platform profile shape, ownership or slug rules | [Creator platform](../objects/creator-platform.md), [creation](../processes/create-platform.md) |
| Public/private visibility or public profile access | [Visibility](../processes/change-platform-visibility.md), [creator platform](../objects/creator-platform.md) |
| API URL/prefix, forwarding, timeouts or caching | [Backend connection](../objects/backend-connection.md), then the affected process |
| Browser request protection or JSON media type | [Backend connection](../objects/backend-connection.md), [authentication](../objects/authentication.md), then the affected mutation |
| Video upload or publishing | [Implementation boundaries](../CONTEXT.md), then the [video roadmap](../video-pipeline-roadmap.md) and its relevant lifecycle contracts |
| Video draft creation, title/summary or optimistic versions | [Content draft](../objects/content-draft.md), [draft management](../processes/manage-video-drafts.md), [creator platform](../objects/creator-platform.md) |
| Memberships or payments | [Implementation boundaries](../CONTEXT.md), then the existing proposed design it links |

## Process

Read a card's direct impacts, check its sources and search actual callers. A card
owns its impact statements; this file only routes. If they disagree, fix the card.
External incoming references were reported as none known; see the
[scope record](../CONTEXT.md) before moves or public-contract changes.

## Outputs and check

A bounded list of implementation and test files for the requested change.
Run the [map check](../_tools/map.mjs) and the application checks selected through
the cards' test links. A map check alone is not an application test.
