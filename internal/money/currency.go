package money

import "slices"

// DefaultCurrency is a scenario's currency when it declares none (MS §9.1).
// @spec-link [[rule_single_currency_label]]
const DefaultCurrency = "USD"

// twoDecimalCurrencies are the ISO 4217 currencies whose minor unit is 2,
// sorted: ISO 4217 list one as published on 2026-09-17, fund codes
// included. A scenario's currency is a label, accepted only from this list
// (MS §9.1).
// @spec-link [[module_money]]
var twoDecimalCurrencies = []string{
	"AED", "AFN", "ALL", "AMD", "AOA", "ARS", "AUD", "AWG", "AZN", "BAM", "BBD", "BDT",
	"BMD", "BND", "BOB", "BOV", "BRL", "BSD", "BTN", "BWP", "BYN", "BZD", "CAD", "CDF",
	"CHE", "CHF", "CHW", "CNY", "COP", "COU", "CRC", "CUP", "CVE", "CZK", "DKK", "DOP",
	"DZD", "EGP", "ERN", "ETB", "EUR", "FJD", "FKP", "GBP", "GEL", "GHS", "GIP", "GMD",
	"GTQ", "GYD", "HKD", "HNL", "HTG", "HUF", "IDR", "ILS", "INR", "IRR", "JMD", "KES",
	"KGS", "KHR", "KPW", "KYD", "KZT", "LAK", "LBP", "LKR", "LRD", "LSL", "MAD", "MDL",
	"MGA", "MKD", "MMK", "MNT", "MOP", "MRU", "MUR", "MVR", "MWK", "MXN", "MXV", "MYR",
	"MZN", "NAD", "NGN", "NIO", "NOK", "NPR", "NZD", "PAB", "PEN", "PGK", "PHP", "PKR",
	"PLN", "QAR", "RON", "RSD", "RUB", "SAR", "SBD", "SCR", "SDG", "SEK", "SGD", "SHP",
	"SLE", "SOS", "SRD", "SSP", "STN", "SVC", "SYP", "SZL", "THB", "TJS", "TMT", "TOP",
	"TRY", "TTD", "TWD", "TZS", "UAH", "USD", "USN", "UYU", "UZS", "VED", "VES", "WST",
	"XAD", "XCD", "XCG", "YER", "ZAR", "ZMW", "ZWG",
}

// TwoDecimalCurrency reports whether code is an ISO 4217 currency with two
// decimals, the only currencies a scenario may declare.
// @spec-link [[module_money]]
// @spec-link [[rule_single_currency_label]]
func TwoDecimalCurrency(code string) bool {
	_, found := slices.BinarySearch(twoDecimalCurrencies, code)
	return found
}
