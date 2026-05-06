package assets

// ShipMeta describes a ship hull's trait.
type ShipMeta struct {
	Name string
	Desc string
}

// ShipMetas[i] corresponds to Ships[i].
var ShipMetas = [5]ShipMeta{
	{"Gunner",     "3-bullet spread shot"},
	{"Twin Blast", "2 parallel bullets"},
	{"Tank",       "Survives 2 hits per life"},
	{"Ace",        "2x move speed"},
	{"Rapid Fire", "2x fire rate"},
}

// Ships holds 5 hull designs. Each is []string (rows top-to-bottom), 3 rows tall.
var Ships = [5][]string{
	{ // Design A
		"  |^|  ",
		" /| |\\ ",
		"/  |  \\",
	},
	{ // Design B
		"  /^\\  ",
		" / | \\ ",
		"/  |  \\",
	},
	{ // Design C
		"  (^)  ",
		" /| |\\ ",
		"/ | | \\",
	},
	{ // Design D
		"  ^^^  ",
		" /| |\\ ",
		"/ | | \\",
	},
	{ // Design E
		"  \\^/  ",
		"  |*|  ",
		" / | \\ ",
	},
}
