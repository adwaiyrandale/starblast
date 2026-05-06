package assets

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
