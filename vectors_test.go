package bip39

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/X-Vlad/go-bip39/wordlists"
)

// languages from testdata/vectors.json that this library has a word list for
var languages = map[string][]string{
	"chinese_simplified":  wordlists.ChineseSimplified,
	"chinese_traditional": wordlists.ChineseTraditional,
	"czech":               wordlists.Czech,
	"english":             wordlists.English,
	"french":              wordlists.French,
	"italian":             wordlists.Italian,
	"japanese":            wordlists.Japanese,
	"korean":              wordlists.Korean,
	"spanish":             wordlists.Spanish,
}

const aboutMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"

func useWordList(t *testing.T, list []string) {
	t.Helper()
	SetWordList(list)
	t.Cleanup(func() { SetWordList(wordlists.English) })
}

func readJSON(t *testing.T, path string, v interface{}) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

// checkVector verifies every public conversion against one vector and returns
// the generated mnemonic.
func checkVector(t *testing.T, entropyHex, password, seedHex string) string {
	t.Helper()
	entropy, err := hex.DecodeString(entropyHex)
	if err != nil {
		t.Fatal(err)
	}
	mnemonic, err := NewMnemonic(entropy)
	if err != nil {
		t.Fatal(err)
	}
	if !IsMnemonicValid(mnemonic) {
		t.Errorf("%s: mnemonic is not valid", entropyHex)
	}
	decoded, err := EntropyFromMnemonic(mnemonic)
	assertNil(t, err)
	assertEqualByteSlices(t, entropy, decoded)
	raw, err := MnemonicToByteArray(mnemonic, true)
	assertNil(t, err)
	assertEqualByteSlices(t, entropy, raw)
	assertEqualString(t, seedHex, hex.EncodeToString(NewSeed(mnemonic, password)))
	checked, err := NewSeedWithErrorChecking(mnemonic, password)
	assertNil(t, err)
	assertEqualString(t, seedHex, hex.EncodeToString(checked))
	return mnemonic
}

func TestOfficialTrezorVectors(t *testing.T) {
	var all map[string][][]string
	readJSON(t, "testdata/vectors.json", &all)

	for name, list := range languages {
		t.Run(name, func(t *testing.T) {
			useWordList(t, list)
			if len(all[name]) != 24 {
				t.Fatalf("expected 24 vectors, got %d", len(all[name]))
			}
			for _, v := range all[name] {
				mnemonic := checkVector(t, v[0], "TREZOR", v[2])
				// the Japanese file is not NFKD, there the seed proves the mnemonic
				if name != "japanese" {
					assertEqualString(t, v[1], mnemonic)
				}
			}
		})
	}
}

func TestOfficialJapaneseVectors(t *testing.T) {
	const (
		password     = "\u334d\u30ac\u30d0\u30f4\u30a1\u3071\u3070\u3050\u309e\u3061\u3062\u5341\u4eba\u5341\u8272"
		passwordNFKD = "\u30e1\u30fc\u30c8\u30eb\u30ab\u3099\u30cf\u3099\u30a6\u3099\u30a1\u306f\u309a\u306f\u3099\u304f\u3099\u309d\u3099\u3061\u3061\u3099\u5341\u4eba\u5341\u8272"
	)
	var vectors []struct{ Entropy, Mnemonic, Passphrase, Seed string }
	readJSON(t, "testdata/test_JP_BIP39.json", &vectors)
	if len(vectors) != 24 {
		t.Fatalf("expected 24 vectors, got %d", len(vectors))
	}

	useWordList(t, wordlists.Japanese)
	for _, v := range vectors {
		assertEqualString(t, password, v.Passphrase)
		checkVector(t, v.Entropy, passwordNFKD, v.Seed)

		// the published form (ideographic spaces, not NFKD) would give another
		// seed, so it must be refused and not silently accepted
		if _, err := NewSeedWithErrorChecking(v.Mnemonic, passwordNFKD); err == nil {
			t.Error("mnemonic that is not NFKD was accepted")
		}
	}
}

// There are no published vectors for 15 and 21 words. These were calculated by a
// separate Python implementation (hashlib) from the official english.txt.
func Test15And21Words(t *testing.T) {
	for _, v := range []vector{
		{
			entropy:  "0000000000000000000000000000000000000000",
			mnemonic: strings.Repeat("abandon ", 14) + "address",
			seed:     "fa08713f46bf5cb48728ceb70e3aae1bc53c5cb7b4e29c5610261d1cbb7be3bed4d805256fec515754d2be35974fc5da678168e9d9bb0cb70948026923b0def3",
		},
		{
			entropy:  "7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f",
			mnemonic: "legal winner thank year wave sausage worth useful legal winner thank year wave sausage wise",
			seed:     "f938c2f3ebd11f1c9057b713d977b5260e4282a57811ab163a9708c4ce15307983ac24c4451c7cb353b2002d0a1ee8a404fa59f0f6aa8323fa9bb61248cf4808",
		},
		{
			entropy:  "8080808080808080808080808080808080808080",
			mnemonic: "letter advice cage absurd amount doctor acoustic avoid letter advice cage absurd amount doctor accident",
			seed:     "bc40a19ec918698b32e3e13ed906006d9e3b9987ba7dee6fc53a824774cc5be68f89b865bbfbac21b2fb99c016e214f54f239f77dd99881c1b81de275c60be3d",
		},
		{
			entropy:  "ffffffffffffffffffffffffffffffffffffffff",
			mnemonic: strings.Repeat("zoo ", 14) + "wrist",
			seed:     "bfee6f9d2bcfa1331bd6482a24abca521e5f7e769498b9a0146672194c7356e4e409be22bc379c8b64fee2aa24b54d3ec20d10a083eaa5d1d6b4b365941ad37c",
		},
		{
			entropy:  "00000000000000000000000000000000000000000000000000000000",
			mnemonic: strings.Repeat("abandon ", 20) + "admit",
			seed:     "e7dadc189d2e8d07ac278d9ec98a1d2d327e4a6b7df494c00cbf2cbf2d3543dac7000fc72d4ada8d9997dc8db388ff22c6d79f604a7455f2df5534a28eee04c6",
		},
		{
			entropy:  "7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f",
			mnemonic: "legal winner thank year wave sausage worth useful legal winner thank year wave sausage worth useful legal winner thank year viable",
			seed:     "99c0597b2bef5ca4859e21075fee0fc931747a30469b6f564d95f74913c357aceb55221b4f4fe6965e871340b45754b1ae59e53da1797b69b30c5fa40ec105b8",
		},
		{
			entropy:  "80808080808080808080808080808080808080808080808080808080",
			mnemonic: "letter advice cage absurd amount doctor acoustic avoid letter advice cage absurd amount doctor acoustic avoid letter advice cage absurd apart",
			seed:     "708f0487a927474944ed882e5f05954656bd82bebcf4119b1233e90ee8b27b16d48a77be2c2aceecc32b07a94a5e9a04d94856a2b9fd7c2362ac4153420ef2e6",
		},
		{
			entropy:  "ffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
			mnemonic: strings.Repeat("zoo ", 20) + "veteran",
			seed:     "4aa0af4ca02ef1d9fa675cd02aa06d318425564e7fadd3d51b6165cc56d77398f28d8522073cd036c2a4a24a83e919211c84500d96cb120084e613ff5fcd96c1",
		},
	} {
		assertEqualString(t, v.mnemonic, checkVector(t, v.entropy, "TREZOR", v.seed))
	}
}

func TestNonCanonicalSpacingIsRejected(t *testing.T) {
	replaceFirst := func(sep string) string { return strings.Replace(aboutMnemonic, " ", sep, 1) }
	for name, mnemonic := range map[string]string{
		"double space":      replaceFirst("  "),
		"leading space":     " " + aboutMnemonic,
		"trailing space":    aboutMnemonic + " ",
		"trailing newline":  aboutMnemonic + "\n",
		"trailing CRLF":     aboutMnemonic + "\r\n",
		"tab":               replaceFirst("\t"),
		"no-break space":    replaceFirst("\u00a0"),
		"ideographic space": strings.ReplaceAll(aboutMnemonic, " ", "\u3000"),
	} {
		t.Run(name, func(t *testing.T) {
			assertFalse(t, IsMnemonicValid(mnemonic))
			_, errEntropy := EntropyFromMnemonic(mnemonic)
			_, errBytes := MnemonicToByteArray(mnemonic)
			_, errSeed := NewSeedWithErrorChecking(mnemonic, "")
			for _, err := range []error{errEntropy, errBytes, errSeed} {
				if !errors.Is(err, ErrInvalidMnemonic) || !strings.Contains(err.Error(), "exactly one space") {
					t.Errorf("expected a spacing error, got %v", err)
				}
			}
		})
	}
}

func TestUnknownWordIsNotLeaked(t *testing.T) {
	_, err := EntropyFromMnemonic(strings.Replace(aboutMnemonic, "about", "abuot", 1))
	if !errors.Is(err, ErrInvalidMnemonic) {
		t.Fatalf("expected ErrInvalidMnemonic, got %v", err)
	}
	if strings.Contains(err.Error(), "abuot") || !strings.Contains(err.Error(), "word 12") {
		t.Errorf("error must have the word position and not the word: %v", err)
	}
}

// Pins the known deviation from BIP39: input is not converted to NFKD. Changing
// this changes the seed of existing wallets, so it must never happen by accident.
func TestNewSeedDoesNotNormalize(t *testing.T) {
	for password, seed := range map[string]string{
		"\u0439":       "27764fcba3d6df67a4f8eaa21cf3e8081db2667caa209c39ea47829f88385fc002599f6da2c22be8807473c9daac0bafb8ed357485b0b571dbf1f40e97342b88",
		"\u0438\u0306": "3d56b96e02857ebef65bd073b9754c5369c27512298d1e89f7571764089e7ce1872d72b6152b2962e7efe0da4d25fdcf59588e57c3d4d935f55adddc9c435ac2", // what BIP39 requires for both
	} {
		assertEqualString(t, seed, hex.EncodeToString(NewSeed(aboutMnemonic, password)))
	}
}

func TestWordListIsCopied(t *testing.T) {
	list := append([]string(nil), wordlists.English...)
	useWordList(t, list)
	list[0] = "changed"
	sort.Sort(sort.Reverse(sort.StringSlice(GetWordList())))

	mnemonic, err := NewMnemonic(make([]byte, 16))
	assertNil(t, err)
	assertEqualString(t, aboutMnemonic, mnemonic)
}

// Meant for go test -race, but also checks that languages are never mixed.
func TestConcurrentSetWordList(t *testing.T) {
	useWordList(t, wordlists.English)
	entropy := make([]byte, 32)
	english, err := NewMnemonic(entropy)
	assertNil(t, err)
	SetWordList(wordlists.Japanese)
	japanese, err := NewMnemonic(entropy)
	assertNil(t, err)

	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				SetWordList(wordlists.English)
				SetWordList(wordlists.Japanese)
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				mnemonic, err := NewMnemonic(entropy)
				if err != nil || (mnemonic != english && mnemonic != japanese) {
					t.Errorf("mixed word lists: %v, %v", mnemonic, err)
				}
				IsMnemonicValid(english)
				_, _ = MnemonicToByteArray(english)
				GetWordIndex("about")
				GetWordList()
			}
		}()
	}
	wg.Wait()
}
