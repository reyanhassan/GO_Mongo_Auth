# MongoDB Setup Guide

This guide will help you set up MongoDB for the Go Auth project. You have **two options**:

## Option 1: MongoDB Atlas (Cloud - RECOMMENDED for Beginners) ⭐

MongoDB Atlas is a free cloud database service. No installation needed!

### Step 1: Create a Free Account
1. Go to [https://www.mongodb.com/cloud/atlas/register](https://www.mongodb.com/cloud/atlas/register)
2. Sign up with your email (it's free!)

### Step 2: Create a Cluster
1. After signing up, click **"Build a Database"**
2. Choose **"FREE"** (M0) tier
3. Select a cloud provider (AWS, Google Cloud, or Azure)
4. Choose a region closest to you
5. Click **"Create"** (takes 1-3 minutes)

### Step 3: Create Database User
1. In the Security section, click **"Database Access"**
2. Click **"Add New Database User"**
3. Choose **"Password"** authentication
4. Enter a username (e.g., `myuser`)
5. Enter a password (save this - you'll need it!)
6. Set privileges to **"Atlas admin"** or **"Read and write to any database"**
7. Click **"Add User"**

### Step 4: Whitelist Your IP Address
1. In Security section, click **"Network Access"**
2. Click **"Add IP Address"**
3. Click **"Add Current IP Address"** (or use `0.0.0.0/0` for all IPs - less secure but easier for testing)
4. Click **"Confirm"**

### Step 5: Get Connection String
1. Click **"Database"** in the left menu
2. Click **"Connect"** on your cluster
3. Choose **"Connect your application"**
4. Copy the connection string (looks like: `mongodb+srv://username:password@cluster0.xxxxx.mongodb.net/?retryWrites=true&w=majority`)
5. Replace `<password>` with your actual password
6. Replace `<username>` with your database username

### Step 6: Update Your Code
Update the connection string in `config/db.go`:
```go
uri := "mongodb+srv://myuser:mypassword@cluster0.xxxxx.mongodb.net/?retryWrites=true&w=majority"
```

**That's it!** Your app will connect to the cloud database.

---

## Option 2: Local MongoDB Installation (Windows)

If you prefer to run MongoDB on your computer:

### Step 1: Download MongoDB
1. Go to [https://www.mongodb.com/try/download/community](https://www.mongodb.com/try/download/community)
2. Select:
   - Version: Latest (7.0 or newer)
   - Platform: Windows
   - Package: MSI
3. Click **"Download"**

### Step 2: Install MongoDB
1. Run the downloaded `.msi` file
2. Choose **"Complete"** installation
3. Check **"Install MongoDB as a Service"**
4. Check **"Install MongoDB Compass"** (GUI tool - optional but helpful)
5. Click **"Install"**

### Step 3: Verify Installation
1. Open Command Prompt or PowerShell
2. Run: `mongod --version`
3. You should see version information

### Step 4: Start MongoDB Service
MongoDB should start automatically as a Windows service. If not:
1. Press `Win + R`, type `services.msc`, press Enter
2. Find **"MongoDB Server"**
3. Right-click → **"Start"** (if not running)

### Step 5: Test Connection
1. Open Command Prompt
2. Run: `mongosh` (or `mongo` on older versions)
3. You should see MongoDB shell prompt

### Step 6: Update Your Code
The default connection string in `config/db.go` should work:
```go
uri := "mongodb://localhost:27017"
```

---

## Testing Your Connection

After setting up MongoDB (either option), test your Go application:

1. Open terminal in the project directory
2. Run: `go run main.go`
3. You should see: `Successfully connected to MongoDB!`

If you see an error:
- **"connection refused"**: MongoDB is not running (local) or wrong connection string
- **"authentication failed"**: Wrong username/password (Atlas)
- **"timeout"**: Network issue or IP not whitelisted (Atlas)

---

## Quick Reference

### MongoDB Atlas Connection String Format:
```
mongodb+srv://USERNAME:PASSWORD@cluster0.xxxxx.mongodb.net/?retryWrites=true&w=majority
```

### Local MongoDB Connection String:
```
mongodb://localhost:27017
```

---

## Need Help?

- MongoDB Atlas Docs: [https://docs.atlas.mongodb.com/](https://docs.atlas.mongodb.com/)
- MongoDB Installation: [https://docs.mongodb.com/manual/installation/](https://docs.mongodb.com/manual/installation/)
