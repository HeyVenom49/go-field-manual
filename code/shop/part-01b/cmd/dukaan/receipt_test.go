package main

import "testing"

func TestFormatReceipt(t *testing.T) {
	items := []lineItem{{"TEA-01", 2}, {"MUG-02", 1}}
	prices := map[string]paise{"TEA-01": 25000, "MUG-02": 19900}
	got, err := formatReceipt(items, prices)
	if err != nil {
		t.Fatal(err)
	}
	want := "" +
		"TEA-01     2 x   ₹250.00 =    ₹500.00\n" +
		"MUG-02     1 x   ₹199.00 =    ₹199.00\n" +
		"-------------------------------------\n" +
		"Total                         ₹699.00\n" +
		"  includes GST (18%)          ₹106.63\n"
	if got != want {
		t.Errorf("receipt:\n%s\nwant:\n%s", got, want)
	}
	if _, err := formatReceipt([]lineItem{{"NOPE-1", 1}}, prices); err == nil {
		t.Error("unknown SKU: want an error")
	}
}
