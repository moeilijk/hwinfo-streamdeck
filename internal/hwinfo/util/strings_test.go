package util

import "testing"

func TestDecodeLegacyKeepsASCIIAndUTF8(t *testing.T) {
	for _, s := range []string{"CPU Package", "RPM", "°C"} {
		if got := DecodeLegacy(s); got != s {
			t.Errorf("DecodeLegacy(%q) = %q, want unchanged", s, got)
		}
	}
}

func TestDecodeLegacyNonLatinCodepageIsMojibake(t *testing.T) {
	// "Ядро" in CP1251. Without the v2 utf fields there is no way to know
	// the codepage, so the ISO8859-1 approximation yields mojibake; this
	// pins the (known-lossy) legacy behavior that PickUTF must bypass.
	cp1251 := "\xdf\xe4\xf0\xee"
	if got := DecodeLegacy(cp1251); got == "Ядро" {
		t.Fatalf("DecodeLegacy unexpectedly decoded CP1251 correctly: %q", got)
	}
}

func TestPickUTFPrefersValidUTF(t *testing.T) {
	utf := append([]byte("Ядро"), 0, 0)
	if got := PickUTF(utf, "mojibake"); got != "Ядро" {
		t.Errorf("PickUTF = %q, want utf field", got)
	}
}

func TestPickUTFFallsBack(t *testing.T) {
	legacy := "CPU Package"
	if got := PickUTF(nil, legacy); got != legacy {
		t.Errorf("PickUTF(nil) = %q, want legacy", got)
	}
	empty := make([]byte, 8)
	if got := PickUTF(empty, legacy); got != legacy {
		t.Errorf("PickUTF(empty) = %q, want legacy", got)
	}
	invalid := append([]byte{0xff, 0xfe, 0x41}, 0)
	if got := PickUTF(invalid, legacy); got != legacy {
		t.Errorf("PickUTF(invalid) = %q, want legacy", got)
	}
}

func TestCString(t *testing.T) {
	if got := CString([]byte{'a', 'b', 0, 'c'}); got != "ab" {
		t.Errorf("CString = %q, want ab", got)
	}
	if got := CString([]byte("abc")); got != "abc" {
		t.Errorf("CString without NUL = %q, want abc", got)
	}
}

func TestSensorName(t *testing.T) {
	for _, c := range []struct{ name, user, orig, want string }{
		{"user name wins", "My CPU", "CPU [#0]: AMD Ryzen 7 9800X3D", "My CPU"},
		{"no user name before v7.33", "", "CPU [#0]: AMD Ryzen 7 9800X3D", "CPU [#0]: AMD Ryzen 7 9800X3D"},
		// As HWiNFO 8 writes the sensors of a remote machine.
		{"remote prefix only", "[view-localhost] ", "[view-localhost] CPU [#0]: AMD Ryzen 7 9800X3D", "[view-localhost] CPU [#0]: AMD Ryzen 7 9800X3D"},
		{"renamed remote sensor", "[view-localhost] My CPU", "[view-localhost] CPU [#0]: AMD Ryzen 7 9800X3D", "[view-localhost] My CPU"},
		{"bracketed user name that is not a prefix", "[spare] ", "Drive: TOSHIBA", "[spare] "},
		{"user name equal to the original", "[a] ", "[a] ", "[a] "},
	} {
		if got := SensorName(c.user, c.orig); got != c.want {
			t.Errorf("%s: SensorName(%q, %q) = %q, want %q", c.name, c.user, c.orig, got, c.want)
		}
	}
}

// The names are the original names HWiNFO 8.60 wrote to shared memory on a
// machine with a GIGABYTE X870E AORUS ELITE WIFI7; the remote ones are the
// same sensors seen through a remote connection.
func TestSensorCategory(t *testing.T) {
	const board = "GIGABYTE X870E AORUS ELITE WIFI7"
	cases := []struct{ orig, want string }{
		{"System: GIGABYTE X870E AORUS ELITE WIFI7", "memory"},
		{"CPU [#0]: AMD Ryzen 7 9800X3D", "cpu"},
		{"CPU [#0]: AMD Ryzen 7 9800X3D: C-State Residency", "cpu"},
		{"CPU [#0]: AMD Ryzen 7 9800X3D: Enhanced", "cpu"},
		{"Memory Timings", "memory"},
		{"GIGABYTE X870E AORUS ELITE WIFI7 (AMD Chipset)", "motherboard"},
		{"GIGABYTE X870E AORUS ELITE WIFI7 (ITE IT8696E)", "motherboard"},
		{"S.M.A.R.T.: TOSHIBA HDWD130 (Z9GNDAKAS) [D:]", "disk"},
		{"S.M.A.R.T.: WDC WD30EFRX-68EUZN0 (WD-WMC4N0E42S55) [G:]", "disk"},
		{"S.M.A.R.T.: Samsung SSD 9100 PRO 1TB (S7YDNJ0Y200715V) [C:]", "disk"},
		{"Drive: TOSHIBA HDWD130 (Z9GNDAKAS) [D:]", "disk"},
		{"Drive: NVMe TrueNAS (2F5C_93AB_93EC_4BF2_A539_305A_8C26_CC46.)", "disk"},
		{"iGPU [#1]: AMD Radeon", "gpu"},
		{"dGPU [#0]: NVIDIA GeForce RTX 4070 Ti SUPER: Gainward RTX 4070 Ti SUPER Phoenix OC", "gpu"},
		{"GPU [#0]: NVIDIA GeForce RTX 3080", "gpu"},
		{"PresentMon", "other"},
		{"Network: RealTek Semiconductor, Device ID: 8922", "network"},
		{"Network: Intel Ethernet Converged Network Adapter X710-2", "network"},
		{"Windows Hardware Errors (WHEA)", "other"},
		{"[view-localhost] System: GIGABYTE X870E AORUS ELITE WIFI7", "memory"},
		{"[view-localhost] GIGABYTE X870E AORUS ELITE WIFI7 (ITE IT8696E)", "motherboard"},
		{"[view-localhost] S.M.A.R.T.: TOSHIBA HDWD130 (Z9GNDAKAS) [D:]", "disk"},
		{"[view-localhost] PresentMon", "other"},
	}
	for _, c := range cases {
		if got := SensorCategory(c.orig, board); got != c.want {
			t.Errorf("SensorCategory(%q) = %q, want %q", c.orig, got, c.want)
		}
	}
}

func TestSensorCategoryWithoutSystemSensor(t *testing.T) {
	if got := SensorCategory("GIGABYTE X870E AORUS ELITE WIFI7 (ITE IT8696E)", ""); got != "other" {
		t.Errorf("mainboard sensor without a board name = %q, want other", got)
	}
}

func TestBoardName(t *testing.T) {
	cases := []struct{ orig, want string }{
		{"System: GIGABYTE X870E AORUS ELITE WIFI7", "GIGABYTE X870E AORUS ELITE WIFI7"},
		{"[view-localhost] System: GIGABYTE X870E AORUS ELITE WIFI7", "GIGABYTE X870E AORUS ELITE WIFI7"},
		{"CPU [#0]: AMD Ryzen 7 9800X3D", ""},
		{"Memory Timings", ""},
	}
	for _, c := range cases {
		if got := BoardName(c.orig); got != c.want {
			t.Errorf("BoardName(%q) = %q, want %q", c.orig, got, c.want)
		}
	}
}

// The original names of a second machine: an Intel CPU on a GIGABYTE
// Z270X-Gaming 7, from a public HWiNFO shared memory sample.
func TestSensorCategorySecondMachine(t *testing.T) {
	const board = "GIGABYTE Z270X-Gaming 7"
	cases := []struct{ orig, want string }{
		{"System: GIGABYTE Z270X-Gaming 7", "memory"},
		{"CPU [#0]: Intel Core i7-7700K", "cpu"},
		{"CPU [#0]: Intel Core i7-7700K: DTS", "cpu"},
		{"CPU [#0]: Intel Core i7-7700K: Enhanced", "cpu"},
		{"CPU [#0]: Intel Core i7-7700K: C-State Residency", "cpu"},
		{"Memory Timings", "memory"},
		{"CPU [#0]: Intel Core i7-7700K: Performance Limit Reasons", "cpu"},
		{"GIGABYTE Z270X-Gaming 7 (ITE IT8686E)", "motherboard"},
		{"GIGABYTE Z270X-Gaming 7 (ITE IT8792E)", "motherboard"},
		{"DIMM Temperature Sensor", "memory"},
		{"S.M.A.R.T.: OCZ-VERTEX460 (OCZ-8S8JCY65H2E6UHP9)", "disk"},
		{"S.M.A.R.T.: Samsung SSD 960 EVO 250GB (S3ESNX0J517998V)", "disk"},
		{"Drive: Intel Raid 0 Volume (Windows10)", "disk"},
		{"GPU [#0]: NVIDIA GeForce RTX 2080 Ti: ", "gpu"},
		{"RTSS", "other"},
		{"Network: Intel Ethernet Connection I219-V", "network"},
		{"Network: Qualcomm/Atheros E2500 PCI-E Gigabit Ethernet Controller", "network"},
		{"Windows Hardware Errors (WHEA)", "other"},
	}
	for _, c := range cases {
		if got := SensorCategory(c.orig, board); got != c.want {
			t.Errorf("SensorCategory(%q) = %q, want %q", c.orig, got, c.want)
		}
	}
}

// A sensor that names the board belongs to the board, wherever the name
// stands and whatever is around it.
func TestSensorCategoryBoardNameAnywhere(t *testing.T) {
	const board = "ROG STRIX X570-E GAMING WIFI"
	for _, orig := range []string{
		"ROG STRIX X570-E GAMING WIFI (Nuvoton NCT6798D)",
		"Embedded Controller: ROG STRIX X570-E GAMING WIFI",
	} {
		if got := SensorCategory(orig, board); got != "motherboard" {
			t.Errorf("SensorCategory(%q) = %q, want motherboard", orig, got)
		}
	}
}
