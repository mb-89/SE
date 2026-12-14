// The shape of a named value (IT2.1, IT2.3). An item names its values in its front matter under `values`: a map
// from #Name to #Value. SE checks each value against #Value, one by one, so one bad value does not hide the others.
package values

import "time"

// #Name is the name of a value: lower-case letters, digits and -.
#Name: =~"^[a-z0-9][a-z0-9-]*$"

// #Unit is the text of a unit, for example bar, m^2 or N/m^2.
#Unit: string & =~"\\S"

// #Text is a text that is not empty.
#Text: string & =~"\\S"

// #Scalar is a number, a true or false, or a text. A text can be a date or a number with a unit: 300 bar.
#Scalar: number | bool | #Text

// #NumText is a number written as a text.
#NumText: =~"^[-+]?([0-9]+\\.?[0-9]*|\\.[0-9]+)([eE][-+]?[0-9]+)?$"

// #Quantity is a number and a unit, written as one text: 300 bar.
#Quantity: =~"^[-+]?([0-9]+\\.?[0-9]*|\\.[0-9]+)([eE][-+]?[0-9]+)? +\\S"

// #Date is a date: 2026-03-01, or midnight UTC as the index keeps a YAML date.
#Date: time.Format("2006-01-02") | =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}T00:00:00Z$"

// #Measured is a value with its unit and its guess mark.
#Measured: close({
	value:  #Scalar
	unit?:  #Unit
	guess?: bool
})

// #WithUnit is a #Measured that has a unit: its value is a number.
#WithUnit: {
	value: number | #NumText
	...
}

// #Derived is a value written as its derivation (C11.b): a calculation over named values, and the unit it gives.
#Derived: close({
	derive: #Text
	unit?:  #Unit
})

// #Value is one named value.
#Value: #Scalar | #Measured | #Derived
