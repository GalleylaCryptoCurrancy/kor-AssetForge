# Mobile sharing

Asset and marketplace details use the native share sheet. The share payload
contains the item title, description, canonical AssetForge URL, and where
supported an image URL.

Cancellation is treated as a normal result. Unexpected native-share failures
are shown to the user and can be retried. Shared asset links use
`https://assetforge.com/assets/<id>`; mobile deep links use
`assetforge://asset/<id>`.
