package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"kinetiq/internal/backup"
	"kinetiq/internal/export"
)

func runBackupCmd(args []string) {
	sub := "run"
	rest := args
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		sub = args[0]
		rest = args[1:]
	}

	switch sub {
	case "run":
		fs := flag.NewFlagSet("backup run", flag.ExitOnError)
		dir := fs.String("dir", os.Getenv("KINETIQ_BACKUP_DIR"), "backup directory")
		keepDays := fs.Int("keep-days", 0, "prune backups older than N days after run")
		keepCount := fs.Int("keep-count", 0, "keep at most N recent backups after run")
		_ = fs.Parse(rest)

		dbURL := requireDatabaseURL()
		svc := backup.NewService(*dir, dbURL)
		s3Driver := export.NewS3StorageDriver()
		svc.SetStorageUploader(func(ctx context.Context, cfg backup.StorageConfig, key string, data io.Reader) error {
			return s3Driver.UploadGzip(ctx, export.StorageConfig{
				Provider:        cfg.Provider,
				BucketName:      cfg.BucketName,
				EndpointURL:     cfg.EndpointURL,
				Region:          cfg.Region,
				AccessKeyID:     cfg.AccessKeyID,
				SecretAccessKey: cfg.SecretAccessKey,
				PrefixPath:      cfg.PrefixPath,
			}, key, data)
		})
		bf, err := svc.RunBackup(context.Background())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Backup created: %s (%d bytes)\nSHA256: %s\n", bf.Name, bf.SizeBytes, bf.SHA256)
		if bf.RemoteKey != "" {
			fmt.Printf("Uploaded to workspace storage: %s\n", bf.RemoteKey)
		}
		if *keepDays > 0 || *keepCount > 0 {
			res, err := svc.Prune(*keepDays, *keepCount)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Prune warning: %v\n", err)
			} else if len(res.Deleted) > 0 {
				fmt.Printf("Pruned %d old backup(s), kept %d\n", len(res.Deleted), res.Kept)
			}
		}

	case "prune":
		fs := flag.NewFlagSet("backup prune", flag.ExitOnError)
		dir := fs.String("dir", os.Getenv("KINETIQ_BACKUP_DIR"), "backup directory")
		keepDays := fs.Int("keep-days", 14, "delete backups older than N days")
		keepCount := fs.Int("keep-count", 10, "keep at most N recent backups")
		_ = fs.Parse(rest)

		svc := backup.NewService(*dir, "")
		res, err := svc.Prune(*keepDays, *keepCount)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Pruned %d backup(s), kept %d\n", len(res.Deleted), res.Kept)

	case "list":
		fs := flag.NewFlagSet("backup list", flag.ExitOnError)
		dir := fs.String("dir", os.Getenv("KINETIQ_BACKUP_DIR"), "backup directory")
		_ = fs.Parse(rest)

		svc := backup.NewService(*dir, "")
		files, err := svc.ListBackups()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if len(files) == 0 {
			fmt.Println("No backups found.")
			return
		}
		for _, f := range files {
			fmt.Printf("%s\t%d bytes\t%s\n", f.Name, f.SizeBytes, f.CreatedAt.Format("2006-01-02T15:04:05Z"))
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown backup subcommand: %s\n", sub)
		fmt.Fprintln(os.Stderr, "Usage: kinetiq backup <run|prune|list> [--dir <path>] [--keep-days <N>] [--keep-count <M>]")
		os.Exit(1)
	}
}
