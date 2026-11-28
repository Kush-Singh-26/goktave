package gui

import (
	"fmt"
	"time"

	ui "github.com/egoist/mygo/ui"

	"github.com/Kush-Singh-26/goktave/internal/lrc"
	"github.com/Kush-Singh-26/goktave/internal/player"
	"github.com/Kush-Singh-26/goktave/internal/provider"
	tui "github.com/Kush-Singh-26/goktave/internal/ui"
)

func (a *App) view(c *ui.Context) {
	c.SetTheme(a.theme)
	interval := a.tick(c)

	c.OnWindowShortcut(0, ui.KeySpace, a.togglePause)
	c.OnWindowShortcut(0, ui.KeyLeft, func() { a.seekBy(-10 * time.Second) })
	c.OnWindowShortcut(0, ui.KeyRight, func() { a.seekBy(10 * time.Second) })
	c.OnWindowShortcut(0, ui.KeyN, a.playNext)
	c.OnWindowShortcut(0, ui.KeyP, a.playPrev)
	c.OnWindowShortcut(0, ui.KeySlash, func() { a.searchHandle.Focus() })
	c.OnWindowShortcut(0, ui.KeyS, func() { a.searchHandle.Focus() })
	c.OnWindowShortcut(0, ui.KeyQ, func() { a.setSide("queue") })
	c.OnWindowShortcut(0, ui.KeyL, func() { a.setSide("liked") })
	c.OnWindowShortcut(0, ui.KeyH, func() { a.setSide("history") })
	c.OnWindowShortcut(0, ui.KeyD, func() { a.setSide("downloads") })

	ui.Row(c).Fill().Children(func() {
		a.sidebar(c)

		ui.Column(c).Grow(1).FillHeight().Children(func() {
			a.topBar(c)
			ui.Column(c).Grow(1).Padding(0, 16, 8, 16).Children(func() {
				a.content(c)
			})
			a.playerBar(c)
		})
	})

	a.dialogs(c)
	if !a.testMode {
		c.After(interval)
	}
}

func (a *App) tick(c *ui.Context) time.Duration {
	if ev, ok := a.eng.PollStatus(); ok {
		a.flash(ev.Message, ev.IsError)
	}
	for _, t := range a.toasts {
		typ := "success"
		if t.err {
			typ = "error"
		}
		c.AddToast(ui.Toast{Title: t.text, Type: typ})
	}
	a.toasts = a.toasts[:0]

	a.state = a.eng.GetState()
	// Stopped and buffering report zero, which is not where the listener is;
	// keep the last real position until playback resumes.
	if a.state == player.StatePlaying || a.state == player.StatePaused {
		a.position = a.eng.GetPlayPosition()
	}
	a.volume = a.eng.GetVolume()

	if !a.sleepUntil.IsZero() && !time.Now().Before(a.sleepUntil) {
		a.sleepUntil = time.Time{}
		a.eng.Stop()
		a.flash("Sleep timer stopped playback", false)
	}

	// Cheap crash insurance: remember the position every few seconds so a
	// relaunch can continue the song.
	if a.state == player.StatePlaying && a.position > 0 && time.Since(a.lastResumeSave) > 5*time.Second {
		a.lastResumeSave = time.Now()
		pos := a.position
		go a.eng.SaveResumePosition(pos)
	}

	if a.state == player.StatePlaying || a.state == player.StateBuffering {
		a.bars = a.eng.GetVisualizerBars(32)
	}

	cur := a.eng.GetCurrentTrack()
	if cur == nil {
		if a.current != nil {
			a.current = nil
			a.currentID = ""
			a.currentStats = nil
			a.lyricsRaw = ""
			a.lyrics = nil
			a.activeLyric = -1
			a.scrolledLyric = -1
			if a.win != nil {
				a.win.SetTitle("Goktave")
			}
		}
	} else if a.currentID != cur.VideoID {
		a.current = cur
		a.currentID = cur.VideoID
		a.playerMarqueeStart = time.Now()
		a.currentStats, _ = a.eng.GetTrackStats(cur.VideoID)
		a.lyricsRaw = ""
		a.lyrics = nil
		a.activeLyric = -1
		a.scrolledLyric = -1
		a.queue = a.eng.GetQueue()
		// A restored track is stopped and the player reports zero, so show
		// the saved position until play resumes there; a track that is
		// starting starts over.
		if a.state == player.StateStopped {
			a.position = a.eng.ResumePosition(cur.VideoID)
		} else {
			a.position = 0
		}
		a.seekPos = a.position.Seconds()
		if a.win != nil {
			a.win.SetTitle("Goktave — " + cur.Title)
		}
	}

	if lyr := a.eng.GetLyrics(); lyr != a.lyricsRaw {
		a.lyricsRaw = lyr
		a.lyrics = lrc.Parse(lyr)
		a.activeLyric = -1
		a.scrolledLyric = -1
	}
	if len(a.lyrics) > 0 {
		at := a.position + a.lyricsOffset
		if at < 0 {
			at = 0
		}
		a.activeLyric = lrc.Active(a.lyrics, at)
	}

	// Artwork may finish loading a frame or two after the track changes.
	if a.albumColor && a.current != nil && a.albumAccentFor != a.current.VideoID {
		if hex := a.art.color(a.current.ThumbURL, artSmall); hex != "" {
			a.albumAccentFor = a.current.VideoID
			a.albumAccent = hex
			a.applyTheme()
		}
	}

	if time.Since(a.lastProgress) > time.Second {
		a.lastProgress = time.Now()
		a.activeDownloads = a.eng.GetActiveDownloads()
		active := len(a.activeDownloads) > 0
		if a.hadDownloads && !active {
			a.refreshDownloads()
		}
		a.hadDownloads = active
	}

	if a.state == player.StatePlaying || a.state == player.StateBuffering {
		return 120 * time.Millisecond
	}
	return time.Second
}

func (a *App) sidebar(c *ui.Context) {
	ui.Column(c).Width(210).FillHeight().Background(a.theme.Surface).Children(func() {
		ui.Row(c).FillWidth().Padding(16, 16).Gap(10).AlignItems(ui.Center).Children(func() {
			if logoBitmap != nil {
				ui.Image(c, logoBitmap).Size(28, 28).Radius(7)
			}
			ui.Text(c, "Goktave").FontSize(18).Bold()
		})
		sb := ui.Sidebar(c, &a.sideID, func() {
			ui.SidebarSection(c, "Browse", nil, func() {
				ui.SidebarItem(c, "search", nil, "Search")
				ui.SidebarItem(c, "now", nil, "Now Playing")
				ui.SidebarItem(c, "queue", nil, "Queue")
			})
			ui.SidebarSection(c, "Library", nil, func() {
				ui.SidebarItem(c, "playlists", nil, "Playlists")
				ui.SidebarItem(c, "liked", nil, "Liked")
				ui.SidebarItem(c, "history", nil, "History")
				ui.SidebarItem(c, "downloads", nil, "Downloads")
			})
			ui.SidebarSection(c, "App", nil, func() {
				ui.SidebarItem(c, "settings", nil, "Settings")
			})
		}).Grow(1).FillWidth()
		if sb.Changed() {
			a.setSide(a.sideID)
		}
	})
}

func (a *App) topBar(c *ui.Context) {
	w, _ := c.Size()
	fieldWidth := float32(300)
	if w < 1000 {
		fieldWidth = 220
	}
	ui.Row(c).FillWidth().Padding(12, 18).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, a.pageTitle()).FontSize(20).Bold().Grow(1)

		search := ui.SearchField(c, &a.query).Width(fieldWidth).Bind(&a.searchHandle)
		if search.Changed() {
			a.scheduleSuggest()
		}
		search.OnSubmit(func() { a.doSearch() })

		if ui.Button(c, "Search").Clicked() {
			a.doSearch()
		}
		if a.searching {
			ui.Spinner(c).Size(18, 18)
		}
	})

	if len(a.suggestions) > 0 && a.page == PageResults {
		ui.Row(c).FillWidth().Padding(0, 18, 8, 18).Gap(6).Children(func() {
			for i, s := range a.suggestions {
				if i >= 6 {
					break
				}
				if ui.Button(c, s).Clicked() {
					a.query = s
					a.doSearch()
				}
			}
		})
	} else if a.query == "" && len(a.searchHistory) > 0 && a.page == PageResults {
		ui.Row(c).FillWidth().Padding(0, 18, 8, 18).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Recent:").TextColor(a.theme.TextMuted).FontSize(12)
			for i, s := range a.searchHistory {
				if i >= 6 {
					break
				}
				if ui.Button(c, s).Clicked() {
					a.query = s
					a.doSearch()
				}
			}
		})
	}
}

func (a *App) pageTitle() string {
	switch a.page {
	case PageResults:
		return "Search"
	case PageNowPlaying:
		return "Now Playing"
	case PageQueue:
		return "Queue"
	case PagePlaylists:
		return "Playlists"
	case PageLiked:
		return "Liked"
	case PageHistory:
		return "History"
	case PageDownloads:
		return "Downloads"
	case PageSettings:
		return "Settings"
	}
	return "Goktave"
}

func (a *App) content(c *ui.Context) {
	switch a.page {
	case PageResults:
		a.resultsPage(c)
	case PageNowPlaying:
		a.nowPlayingPage(c)
	case PageQueue:
		a.queuePage(c)
	case PagePlaylists:
		a.playlistsPage(c)
	case PageLiked:
		a.likedPage(c)
	case PageHistory:
		a.historyPage(c)
	case PageDownloads:
		a.downloadsPage(c)
	case PageSettings:
		a.settingsPage(c)
	}
}

func (a *App) sectionHeader(c *ui.Context, title string, actions func()) {
	ui.Row(c).FillWidth().Padding(8, 4).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(16).Bold().Grow(1)
		if actions != nil {
			ui.Row(c).Gap(6).Children(actions)
		}
	})
}

func (a *App) emptyText(c *ui.Context, msg string) {
	ui.Text(c, msg).TextColor(a.theme.TextMuted).Padding(16).FontSize(13)
}

func (a *App) resultsPage(c *ui.Context) {
	a.sectionHeader(c, "Results", func() {
		if len(a.results) > 0 && ui.Button(c, "Play all").Clicked() {
			a.playAll(a.results)
		}
	})
	ui.List(c, &a.resultList, len(a.results), func(i int) {
		a.trackRow(c, a.results[i], "")
	}).Grow(1).FillWidth().Children(func() {
		if a.searching {
			ui.Row(c).Padding(16).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spinner(c).Size(16, 16)
				ui.Text(c, "Searching…").TextColor(a.theme.TextMuted)
			})
		} else if len(a.results) == 0 {
			a.emptyText(c, "Search YouTube Music to find tracks.")
		}
	})
}

func (a *App) trackRow(c *ui.Context, t provider.Track, playlist string) {
	row := ui.ButtonBase(c).OnClick(func() { a.play(t) }).Padding(6, 8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			a.rowArt(c, t, 40)

			ui.Column(c).Grow(1).Children(func() {
				ui.Text(c, t.Title).NoWrap().FontSize(14)
				ui.Text(c, fmt.Sprintf("%s · %s", t.Artist, fmtDuration(t.Duration))).
					TextColor(a.theme.TextMuted).FontSize(12).NoWrap()
			})

			if t.LocalPath != "" {
				ui.Text(c, "cached").TextColor(a.theme.Success).FontSize(11)
			}

			liked := a.likedSet[t.VideoID]
			label := "♡"
			if liked {
				label = "♥"
			}
			if ui.Button(c, label).Tooltip("Like").Clicked() {
				a.toggleLike(t)
			}
			if ui.Button(c, "+").Tooltip("Add to queue").Clicked() {
				a.queueTrack(t)
			}
		})
	})

	bg := a.theme.Surface
	if row.Hovered() {
		bg = a.theme.SurfaceHover
	}
	row.Background(bg).Radius(6).ContextMenu(func(m *ui.Menu) {
		if m.Item("Play").Chosen() {
			a.play(t)
		}
		if m.Item("Add to Queue").Chosen() {
			a.queueTrack(t)
		}
		if m.Item("Download").Chosen() {
			a.download(t)
		}
		if t.LocalPath != "" {
			if m.Item("Delete Download").Chosen() {
				a.deleteDownload(t)
			}
		}
		if liked := a.likedSet[t.VideoID]; liked {
			if m.Item("Remove Like").Chosen() {
				a.toggleLike(t)
			}
		} else if m.Item("Like").Chosen() {
			a.toggleLike(t)
		}
		if playlist != "" {
			if m.Item("Remove from Playlist").Danger().Chosen() {
				a.removeFromPlaylist(playlist, t.VideoID)
			}
		}
		m.Separator()
		if m.Item("Start radio").Chosen() {
			a.startRadio(t)
		}
		if m.Item("More like this").Chosen() {
			a.biasTrack(t, biasStepGUI)
		}
		if m.Item("Less like this").Chosen() {
			a.biasTrack(t, -biasStepGUI)
		}
		avoidLabel := "Avoid artist"
		if a.eng.IsArtistAvoided(t.Artist) {
			avoidLabel = "Allow artist again"
		}
		if m.Item(avoidLabel).Chosen() {
			a.toggleArtistAvoid(t.Artist)
		}
		m.Separator()
		for _, p := range a.playlists {
			if m.Item("Add to " + p.Name).Chosen() {
				a.addToPlaylist(p.Name, t.VideoID)
			}
		}
	})
}

func (a *App) rowArt(c *ui.Context, t provider.Track, size float32) {
	if bmp := a.art.get(t.ThumbURL, artSmall); bmp != nil {
		ui.Image(c, bmp).Size(size, size).Radius(4)
		return
	}
	ui.Box(c).Size(size, size).Background(a.theme.SurfaceHover).Radius(4).Children(func() {
		ui.Text(c, "♪").TextColor(a.theme.TextMuted).FontSize(size * 0.45)
	})
}

func (a *App) nowPlayingPage(c *ui.Context) {
	if a.current == nil {
		a.emptyText(c, "Nothing is playing. Pick a track from Search or your library.")
		return
	}
	t := *a.current

	ui.Row(c).Fill().Gap(24).Padding(12).Children(func() {
		ui.Column(c).Width(300).Gap(10).Children(func() {
			if bmp := a.art.get(t.ThumbURL, artLarge); bmp != nil {
				ui.Image(c, bmp).Size(280, 280).Radius(10)
			} else {
				ui.Box(c).Size(280, 280).Background(a.theme.SurfaceHover).Radius(10).Children(func() {
					ui.Text(c, "♪").FontSize(90).TextColor(a.theme.TextMuted)
				})
			}

			ui.Text(c, t.Title).FontSize(20).Bold().Wrap()
			ui.Text(c, t.Artist).FontSize(14).TextColor(a.theme.TextMuted)
			if t.Album != "" {
				ui.Text(c, t.Album).FontSize(12).TextColor(a.theme.TextMuted)
			}
			label, low := a.eng.GetAudioQuality()
			if label != "" {
				ui.Text(c, label).FontSize(11).TextColor(a.theme.TextMuted)
				_ = low
			}
			if stats := a.currentStats; stats != nil && stats.PlayCount > 0 {
				line := fmt.Sprintf("%d plays · %d completed · %.0f%% avg",
					stats.PlayCount, stats.CompletionCount, stats.AvgCompletion*100)
				if stats.SkipCount > 0 {
					line += fmt.Sprintf(" · %d skips", stats.SkipCount)
				}
				ui.Text(c, line).FontSize(11).TextColor(a.theme.TextMuted)
			}
			if reason := a.eng.GetRecommendationReason(t.VideoID); reason != "" {
				ui.Text(c, "Why: "+reason).FontSize(11).TextColor(a.theme.Accent).Wrap()
			}

			ui.Row(c).Gap(8).Children(func() {
				label := "♡ Like"
				if a.likedSet[t.VideoID] {
					label = "♥ Liked"
				}
				if ui.Button(c, label).Clicked() {
					a.toggleLike(t)
				}
				if ui.Button(c, "Download").Clicked() {
					a.download(t)
				}
			})
			ui.Row(c).Gap(8).Children(func() {
				if ui.Button(c, "Add to Queue").Clicked() {
					a.queueTrack(t)
				}
				if ui.Button(c, "Start radio").Clicked() {
					a.startRadio(t)
				}
			})
		})

		ui.Column(c).Grow(1).FillHeight().Children(func() {
			a.sectionHeader(c, "Lyrics", func() {
				if ui.Button(c, "−0.5s").Tooltip("Show lyrics earlier").Clicked() {
					a.adjustLyricsOffset(-500 * time.Millisecond)
				}
				ui.Text(c, fmt.Sprintf("%+.1fs", a.lyricsOffset.Seconds())).
					FontSize(11).TextColor(a.theme.TextMuted)
				if ui.Button(c, "＋0.5s").Tooltip("Show lyrics later").Clicked() {
					a.adjustLyricsOffset(500 * time.Millisecond)
				}
			})
			ui.Column(c).Grow(1).Background(a.theme.Surface).Radius(8).Children(func() {
				a.lyricsView(c)
			})
		})
	})
}

func (a *App) lyricsView(c *ui.Context) {
	if len(a.lyrics) == 0 {
		text := a.lyricsRaw
		if text == "" {
			text = "No lyrics available for this track."
		}
		ui.Text(c, text).TextColor(a.theme.TextMuted).Padding(16).Wrap()
		return
	}

	if a.activeLyric != a.scrolledLyric && a.activeLyric >= 0 {
		a.lyricList.ScrollTo(a.activeLyric, ui.Center)
		a.scrolledLyric = a.activeLyric
	}
	ui.List(c, &a.lyricList, len(a.lyrics), func(i int) {
		line := a.lyrics[i]
		color := a.theme.TextMuted
		size := float32(14)
		if i == a.activeLyric {
			color = a.theme.Accent
			size = 16
		}
		row := ui.ButtonBase(c).Padding(4, 12).OnClick(func() { a.seek(line.Time) })
		row.Children(func() {
			ui.Text(c, line.Text).TextColor(color).FontSize(size)
		})
	}).Grow(1).FillWidth()
}

func (a *App) queuePage(c *ui.Context) {
	a.sectionHeader(c, "Up Next", func() {
		if ui.Button(c, "Shuffle").Clicked() {
			a.eng.Shuffle()
			a.queue = a.eng.GetQueue()
		}
		if ui.Button(c, "Smart Shuffle").Clicked() {
			a.eng.SmartShuffle()
			a.queue = a.eng.GetQueue()
		}
		if ui.Button(c, "Clear").Clicked() {
			a.eng.ClearQueue()
			a.queue = a.eng.GetQueue()
		}
	})

	a.queueList.Reorder = func(rows []int, to int) {
		if len(rows) != 1 {
			return
		}
		from := rows[0]
		if to > from {
			to--
		}
		if from == to {
			return
		}
		a.eng.MoveInQueue(from, to)
		a.queue = a.eng.GetQueue()
	}

	ui.List(c, &a.queueList, len(a.queue), func(i int) {
		t := a.queue[i]
		row := ui.ButtonBase(c).Padding(6, 8).OnClick(func() {
			go func() {
				if err := a.eng.PlayFromQueue(i); err != nil {
					a.post(func() { a.flash(err.Error(), true) })
				}
			}()
		}).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, fmt.Sprintf("%d", i+1)).Width(24).TextColor(a.theme.TextMuted).FontSize(12)
				a.rowArt(c, t, 32)
				ui.Column(c).Grow(1).Children(func() {
					ui.Text(c, t.Title).NoWrap().FontSize(13)
					ui.Text(c, t.Artist).TextColor(a.theme.TextMuted).FontSize(11).NoWrap()
					if reason := a.eng.GetRecommendationReason(t.VideoID); reason != "" {
						ui.Text(c, "↳ "+reason).TextColor(a.theme.Accent).FontSize(10).NoWrap()
					}
				})
				if ui.Button(c, "Play").Clicked() {
					go func() {
						if err := a.eng.PlayFromQueue(i); err != nil {
							a.post(func() { a.flash(err.Error(), true) })
						}
					}()
				}
				if ui.Button(c, "✕").Tooltip("Remove").Clicked() {
					a.eng.RemoveFromQueue(i)
					a.queue = a.eng.GetQueue()
				}
			})
		})
		bg := a.theme.Surface
		if row.Hovered() {
			bg = a.theme.SurfaceHover
		}
		row.Background(bg).Radius(6)
	}).Grow(1).FillWidth().Children(func() {
		if len(a.queue) == 0 {
			a.emptyText(c, "The queue is empty.")
		}
	})
}

func (a *App) playlistsPage(c *ui.Context) {
	ui.Row(c).Fill().Gap(16).Children(func() {
		ui.Column(c).Width(280).Children(func() {
			a.sectionHeader(c, "Playlists", func() {
				if ui.Button(c, "New").Clicked() {
					a.showNewPlaylist = true
				}
			})
			ui.List(c, &a.playlistList, len(a.playlists), func(i int) {
				p := a.playlists[i]
				row := ui.ButtonBase(c).Padding(8, 10).OnClick(func() {
					a.pageID = p.Name
					a.playlistTracks = nil
					a.refreshPlaylistTracks(p.Name)
				}).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Column(c).Grow(1).Children(func() {
							ui.Text(c, p.Name).FontSize(14)
							ui.Text(c, fmt.Sprintf("%d tracks", len(p.TrackIDs))).
								TextColor(a.theme.TextMuted).FontSize(11)
						})
						if ui.Button(c, "▶").Tooltip("Play playlist").Clicked() {
							go func() {
								if err := a.eng.PlayPlaylist(p.Name); err != nil {
									a.post(func() { a.flash(err.Error(), true) })
								}
							}()
						}
					})
				})
				bg := a.theme.Surface
				if p.Name == a.pageID {
					bg = a.theme.SurfacePressed
				} else if row.Hovered() {
					bg = a.theme.SurfaceHover
				}
				row.Background(bg).Radius(6).ContextMenu(func(m *ui.Menu) {
					if m.Item("Delete Playlist").Danger().Chosen() {
						a.deleteTarget = p.Name
						a.showDelete = true
					}
				})
			}).Grow(1).FillWidth().Children(func() {
				if len(a.playlists) == 0 {
					a.emptyText(c, "No playlists yet.")
				}
			})
		})

		ui.Column(c).Grow(1).Children(func() {
			title := "Tracks"
			if a.pageID != "" {
				title = a.pageID
			}
			a.sectionHeader(c, title, func() {
				if a.pageID != "" && len(a.playlistTracks) > 0 {
					if ui.Button(c, "Play All").Clicked() {
						go func() {
							if err := a.eng.PlayPlaylist(a.pageID); err != nil {
								a.post(func() { a.flash(err.Error(), true) })
							}
						}()
					}
					if ui.Button(c, "Download All").Clicked() {
						a.downloadAll(a.playlistTracks)
					}
				}
			})
			ui.List(c, &a.playlistTracksList, len(a.playlistTracks), func(i int) {
				a.trackRow(c, a.playlistTracks[i], a.pageID)
			}).Grow(1).FillWidth().Children(func() {
				if a.pageID == "" {
					a.emptyText(c, "Select a playlist.")
				} else if len(a.playlistTracks) == 0 {
					a.emptyText(c, "This playlist is empty.")
				}
			})
		})
	})
}

func (a *App) likedPage(c *ui.Context) {
	a.sectionHeader(c, "Liked Tracks", func() {
		if len(a.liked) > 0 {
			if ui.Button(c, "Play All").Clicked() {
				tracks := a.liked
				go func() {
					if err := a.eng.PlayTracks(tracks); err != nil {
						a.post(func() { a.flash(err.Error(), true) })
					}
				}()
			}
			if ui.Button(c, "Download All").Clicked() {
				a.downloadAll(a.liked)
			}
		}
	})
	ui.List(c, &a.likedList, len(a.liked), func(i int) {
		a.trackRow(c, a.liked[i], "")
	}).Grow(1).FillWidth().Children(func() {
		if len(a.liked) == 0 {
			a.emptyText(c, "No liked tracks yet.")
		}
	})
}

func (a *App) historyPage(c *ui.Context) {
	a.sectionHeader(c, "History", func() {
		if len(a.history) > 0 {
			if ui.Button(c, "Play All").Clicked() {
				tracks := a.history
				go func() {
					if err := a.eng.PlayTracks(tracks); err != nil {
						a.post(func() { a.flash(err.Error(), true) })
					}
				}()
			}
		}
	})
	ui.List(c, &a.historyList, len(a.history), func(i int) {
		a.trackRow(c, a.history[i], "")
	}).Grow(1).FillWidth().Children(func() {
		if len(a.history) == 0 {
			a.emptyText(c, "No listening history yet.")
		}
	})
}

func (a *App) downloadsPage(c *ui.Context) {
	a.sectionHeader(c, "Downloads", func() {
		if len(a.downloads) > 0 && ui.Button(c, "Play all").Clicked() {
			a.playAll(a.downloads)
		}
		if ui.Button(c, "Refresh").Clicked() {
			a.refreshDownloads()
		}
	})
	for id, p := range a.activeDownloads {
		ui.Row(c).FillWidth().Padding(6, 10).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, id).FontSize(11).TextColor(a.theme.TextMuted).Width(140).NoWrap()
			ui.Progress(c, p).Grow(1).Height(6)
			ui.Text(c, fmt.Sprintf("%d%%", int(p*100))).FontSize(11).TextColor(a.theme.TextMuted)
		})
	}
	ui.List(c, &a.downloadList, len(a.downloads), func(i int) {
		t := a.downloads[i]
		row := ui.ButtonBase(c).Padding(6, 8).OnClick(func() { a.play(t) }).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
				a.rowArt(c, t, 36)
				ui.Column(c).Grow(1).Children(func() {
					ui.Text(c, t.Title).NoWrap().FontSize(13)
					ui.Text(c, t.Artist).TextColor(a.theme.TextMuted).FontSize(11).NoWrap()
				})
				if ui.Button(c, "Delete").Clicked() {
					a.deleteDownload(t)
				}
			})
		})
		bg := a.theme.Surface
		if row.Hovered() {
			bg = a.theme.SurfaceHover
		}
		row.Background(bg).Radius(6)
	}).Grow(1).FillWidth().Children(func() {
		if len(a.downloads) == 0 {
			a.emptyText(c, "No downloaded tracks.")
		}
	})
}

func (a *App) settingsPage(c *ui.Context) {
	ui.Scroll(c).Grow(1).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Gap(14).Padding(12).Children(func() {
			a.sectionHeader(c, "Playback & Cache", nil)

			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, "Cache limit").Width(160)
				s := ui.StepSlider(c, &a.cacheLimit, 0.1, 10, 0.1).Grow(1)
				if s.Changed() {
					a.saveSettings()
				}
				ui.Text(c, fmt.Sprintf("%.1f GB", a.cacheLimit)).Width(70).TextColor(a.theme.TextMuted)
			})

			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, "Cache size").Width(160)
				ui.Text(c, fmt.Sprintf("%.2f MB", float64(a.cacheSize)/(1024*1024))).
					TextColor(a.theme.TextMuted).Grow(1)
				if ui.Button(c, "Clear cache").Clicked() {
					a.showClear = true
				}
			})

			a.sectionHeader(c, "Appearance", nil)

			themeNames := make([]string, len(tui.Themes))
			for i := range tui.Themes {
				themeNames[i] = tui.Themes[i].Name
			}
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, "Theme").Width(160)
				sel := ui.Select(c, &a.themeName, themeNames).Grow(1)
				if sel.Changed() {
					a.saveSettings()
				}
			})

			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, "Accent").Width(160)
				labels := accentLabels()
				current := accentLabel(a.accent)
				ui.Select(c, &current, labels).Grow(1).OnChange(func() {
					if current == "Theme default" {
						a.accent = ""
					} else {
						a.accent = current
					}
					a.saveSettings()
				})
			})

			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				if ui.Checkbox(c, &a.albumColor, "Colour accents from the current artwork").Changed() {
					a.applyTheme()
					a.saveSettings()
				}
			})

			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, "Visualizer").Width(160)
				ui.Segmented(c, &a.vizMode, "Gradient", "Solid", "Rainbow", "Dual").OnChange(func() {
					a.saveSettings()
				}).Grow(1)
			})

			a.sectionHeader(c, "Recommendations", nil)

			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, "Mode").Width(160)
				sel := ui.Select(c, &a.recMode, []string{"balanced", "familiar", "discover"}).Grow(1)
				if sel.Changed() {
					a.eng.SetRecommendationMode(a.recMode)
					a.saveSettings()
				}
			})

			a.sectionHeader(c, "Scrobbling", nil)

			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				if ui.Checkbox(c, &a.lbEnabled, "Scrobble to ListenBrainz").Changed() {
					a.saveSettings()
				}
			})

			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, "Token").Width(160)
				ui.TextInput(c, &a.lbToken).Grow(1)
				if ui.Button(c, "Save").Clicked() {
					a.saveSettings()
					a.flash("ListenBrainz token saved", false)
				}
				if ui.Button(c, "Test").Clicked() {
					a.testListenBrainz()
				}
			})

			ui.Text(c, "A listen is submitted after half the track or four minutes. "+
				"Tokens are created on your ListenBrainz profile page.").
				FontSize(11).TextColor(a.theme.TextMuted).Wrap()
		})
	})
}

func marqueePlayerText(s string, maxLen int, elapsed time.Duration) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen <= 0 {
		return ""
	}
	// Hold the beginning long enough to read, then move one character at a
	// time and pause again when the end of the name is visible.
	visible := maxLen
	cycle := append(append([]rune(nil), runes...), []rune("   ")...)
	maxOffset := len(cycle) - visible
	if elapsed > 1500*time.Millisecond {
		cycleDuration := time.Duration(maxOffset) * 280 * time.Millisecond
		if cycleDuration > 0 {
			phase := (elapsed - 1500*time.Millisecond) % (cycleDuration + 1200*time.Millisecond)
			if phase > cycleDuration {
				phase = cycleDuration
			}
			step := int(phase / (280 * time.Millisecond))
			return string(cycle[step : step+visible])
		}
	}
	return string(runes[:visible])
}

func (a *App) playerBar(c *ui.Context) {
	w, _ := c.Size()
	compact := w < 1000
	titleWidth := float32(200)
	if compact {
		titleWidth = 96
	}
	ui.Row(c).FillWidth().Padding(10, 14).Gap(12).AlignItems(ui.Center).
		Background(a.theme.Surface).Border(1, a.theme.Border).Children(func() {
		if a.current == nil {
			ui.Text(c, "Nothing playing").TextColor(a.theme.TextMuted).FontSize(13)
			return
		}
		t := *a.current

		cover := ui.ButtonBase(c).OnClick(func() { a.setSide("now") })
		if bmp := a.art.get(t.ThumbURL, artSmall); bmp != nil {
			cover.Children(func() { ui.Image(c, bmp).Size(52, 52).Radius(6) })
		} else {
			cover.Children(func() {
				ui.Box(c).Size(52, 52).Background(a.theme.SurfaceHover).Radius(6).Children(func() {
					ui.Text(c, "♪").TextColor(a.theme.TextMuted)
				})
			})
		}

		ui.Column(c).Width(titleWidth).ClipX().Children(func() {
			maxChars := 21
			if compact {
				maxChars = 11
			}
			elapsed := time.Since(a.playerMarqueeStart)
			title := marqueePlayerText(t.Title, maxChars, elapsed)
			artist := marqueePlayerText(t.Artist, maxChars, elapsed)
			ui.Text(c, title).NoWrap().FontSize(13).Bold()
			ui.Text(c, artist).NoWrap().FontSize(11).TextColor(a.theme.TextMuted)
		})
		if len([]rune(t.Title)) > 21 || len([]rune(t.Artist)) > 21 ||
			(compact && (len([]rune(t.Title)) > 11 || len([]rune(t.Artist)) > 11)) {
			c.After(120 * time.Millisecond)
		}

		if ui.Button(c, "⏮").Tooltip("Previous").Clicked() {
			a.playPrev()
		}
		playLabel := "▶"
		if a.state == player.StatePlaying {
			playLabel = "⏸"
		}
		if ui.Button(c, playLabel).Tooltip("Play/Pause").Clicked() {
			a.togglePause()
		}
		if ui.Button(c, "⏭").Tooltip("Next").Clicked() {
			a.playNext()
		}

		ui.Column(c).Grow(1).Gap(2).Children(func() {
			dur := float64(t.Duration)
			if dur <= 0 {
				dur = 1
			}
			s := ui.Slider(c, &a.seekPos, 0, dur).Label("Seek")
			// Read the drag state before touching seekPos: the slider applies
			// its input during the build above, so syncing first would snap the
			// knob back to the playback position on the first drag frame.
			_, held := s.PressedButton()
			dragging := held || s.Dragging()
			released := false
			if dragging {
				a.seeking = true
			} else if a.seeking {
				a.seeking = false
				released = true
				a.seek(time.Duration(a.seekPos * float64(time.Second)))
			} else if s.Changed() {
				a.seek(time.Duration(a.seekPos * float64(time.Second)))
			}
			// A restarting player reports zero until the stream is primed at
			// the new offset; hold the knob where the listener put it.
			if !a.seeking && !released &&
				(a.state == player.StatePlaying || a.state == player.StatePaused) {
				a.seekPos = a.position.Seconds()
			}
			pos := a.position
			if a.seeking {
				pos = time.Duration(a.seekPos * float64(time.Second))
			}
			ui.Row(c).FillWidth().Children(func() {
				ui.Text(c, fmtDuration(int(pos.Seconds()))).FontSize(10).TextColor(a.theme.TextMuted)
				ui.Spacer(c).Grow(1)
				ui.Text(c, fmtDuration(t.Duration)).FontSize(10).TextColor(a.theme.TextMuted)
			})
		})

		if !compact {
			a.visualizer(c)
		}

		sleepLabel := "🌙"
		if !a.sleepUntil.IsZero() {
			sleepLabel = "🌙 " + fmtDuration(int(time.Until(a.sleepUntil).Seconds()))
		}
		ui.MenuButton(c, sleepLabel, func(m *ui.Menu) {
			if m.Item("Off").Chosen() {
				a.setSleep(0)
			}
			for _, opt := range []struct {
				label string
				d     time.Duration
			}{
				{"15 minutes", 15 * time.Minute},
				{"30 minutes", 30 * time.Minute},
				{"45 minutes", 45 * time.Minute},
				{"1 hour", time.Hour},
			} {
				if m.Item(opt.label).Chosen() {
					a.setSleep(opt.d)
				}
			}
			m.Separator()
			if m.Item("Stop after this track").Checked(a.eng.StopAfterCurrent()).Chosen() {
				a.eng.SetStopAfterCurrent(!a.eng.StopAfterCurrent())
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, "🔊").FontSize(12)
			v := ui.Slider(c, &a.volume, 0, 2).Width(90).Label("Volume")
			if v.Changed() {
				a.eng.SetVolume(a.volume)
			}
		})
	})
}

func (a *App) visualizer(c *ui.Context) {
	ui.Box(c).Width(130).Height(34).Draw(func(p *ui.Painter, r ui.Rect) {
		n := len(a.bars)
		if n == 0 {
			return
		}
		bw := r.W / float32(n)
		for i, v := range a.bars {
			if v < 0 {
				v = 0
			}
			if v > 1 {
				v = 1
			}
			h := float32(v)*r.H - 1
			if h < 2 {
				h = 2
			}
			col := a.barColor(i, n)
			p.Fill(ui.Rect{X: r.X + float32(i)*bw, Y: r.Y + r.H - h, W: bw * 0.65, H: h}, col, 1)
		}
	})
}

func (a *App) barColor(i, n int) ui.Color {
	switch a.vizMode {
	case 1:
		return a.theme.Accent
	case 2:
		return ui.Oklch(0.72, 0.16, float32(i)/float32(n)*360)
	case 3:
		return a.theme.Accent.Mix(a.theme.Warning, float32(i)/float32(n))
	default:
		if len(a.spectrum) == 0 {
			return a.theme.Accent
		}
		return a.spectrum[i%len(a.spectrum)]
	}
}

func (a *App) dialogs(c *ui.Context) {
	if a.showNewPlaylist {
		ui.Modal(c, &a.showNewPlaylist, func() {
			ui.Column(c).Width(360).Gap(12).Padding(20).Background(a.theme.Surface).Radius(10).
				Border(1, a.theme.Border).Children(func() {
				ui.Text(c, "New Playlist").FontSize(16).Bold()
				input := ui.TextInput(c, &a.newPlaylist)
				input.OnSubmit(func() { a.createPlaylist() })
				ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
					if ui.Button(c, "Cancel").Clicked() {
						a.showNewPlaylist = false
					}
					if ui.PrimaryButton(c, "Create").Clicked() {
						a.createPlaylist()
					}
				})
			})
		})
	}

	if a.showDelete && a.deleteTarget != "" {
		switch ui.AlertDialog(c, &a.showDelete, "Delete playlist?",
			`Delete "`+a.deleteTarget+`"? This cannot be undone.`, "Cancel", "Delete") {
		case 1:
			a.deletePlaylist(a.deleteTarget)
		}
	}

	if a.showClear {
		switch ui.AlertDialog(c, &a.showClear, "Clear cache?",
			"All downloaded audio files will be removed.", "Cancel", "Clear") {
		case 1:
			a.clearCache()
		}
	}
}

func fmtDuration(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	m := seconds / 60
	s := seconds % 60
	return fmt.Sprintf("%d:%02d", m, s)
}

func accentLabels() []string {
	labels := make([]string, len(tui.AccentPresets))
	for i, p := range tui.AccentPresets {
		labels[i] = accentLabel(p)
	}
	return labels
}
