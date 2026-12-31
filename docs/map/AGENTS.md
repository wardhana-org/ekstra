# Ekstra system map

This map routes coding work to source and tests. Read one relevant card, then
verify its source before editing. A creator's **platform** is the `Platform`
domain object; an auth **session** is distinct from the frontend `Session` state.

| Question | Read next |
| --- | --- |
| How do users, tokens, cookies and sessions connect? | [Authentication](objects/authentication.md) |
| Who owns a platform, and who can see it? | [Creator platform](objects/creator-platform.md) |
| How does Next.js reach Go? | [Backend connection](objects/backend-connection.md) |
| How do login and expired sessions work? | [Login and renewal](processes/login-and-session-renewal.md) |
| How is a creator platform created? | [Create platform](processes/create-platform.md) |
| How does making a platform public/private work? | [Visibility](processes/change-platform-visibility.md) |
| How are video drafts created, reopened and edited without storage? | [Draft management](processes/manage-video-drafts.md) |
| In what order should the proposed video pipeline be built? | [Video implementation roadmap](video-pipeline-roadmap.md) |
| What should I inspect before changing something? | [Change-impact index](effects/CONTEXT.md) |
| What is implemented versus proposed? | [Map context](CONTEXT.md) |
| What else is mapped? | [Object index](objects/_index.md) / [Process index](processes/_index.md) |
| How do I extend or check the map? | [Schema and maintenance](_meta/schema.md) |
| How was this first version checked? | [Initial verification](check.md) |

Preserve the narrower [frontend instructions](../../frontend/AGENTS.md).
