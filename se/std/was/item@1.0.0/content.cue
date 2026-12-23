// The base template of the items of SE, se-std/item (SET1.4, W1). Each item a person reviews has these fields. A
// child template lists se-std/item in its ancestry and may only narrow what is here.

template: {name: "item", version: "1.0.0", ancestry: [], home: "front-matter"}

// Item is the open shape that a child embeds; #Item is the closed template of items of this template itself.
Item: {
	// The ID of the item, for example F43 or SP2.
	id!: string & =~"^[A-Z]+[0-9]+(\\.[a-z0-9]+)?$"
	// A short title in sentence case.
	title!: string & !=""
	// Where the item is in its life.
	status: "draft" | "review" | "done" | *"draft"
	// The template of this item, as se-std/item/<name>@<version>. The gate sets it.
	template?: string
	// Free tags that pick guidance.
	tags?: [...string]
}

#Item: Item
