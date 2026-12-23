// Command bot plays many runs by itself and prints a report. Change a number in
// sim/, run it again, and compare.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"knifedrop/bot"
)

func main() {
	log.SetFlags(0)
	runs := flag.Int("runs", 100, "how many runs to play with each build and style")
	seed := flag.Uint64("seed", 1, "the first seed. The same seeds always give the same report")
	techniques := flag.Bool("techniques", false, "compare each technique, instead of each build and style")
	flag.Parse()
	if *runs < 1 {
		log.Fatal("it needs to play at least one run")
	}
	if *techniques {
		if err := bot.CompareTechniques(os.Stdout, *runs, *seed); err != nil {
			log.Fatal(err)
		}
		return
	}
	start, builds := time.Now(), bot.Builds()
	results, err := bot.PlayAll(builds, bot.Styles, *runs, *seed)
	if err != nil {
		log.Fatal(err)
	}
	results.Print(os.Stdout, builds, bot.Styles)
	fmt.Printf("\nPlayed %d runs in %.0f seconds.\n", *runs*len(builds)*len(bot.Styles), time.Since(start).Seconds())
}
