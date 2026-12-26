This is lightweight filesystem designed for learning

A disk

There are two different sector sizes here.

Logical sector size (512 bytes)

This is the smallest addressable unit exposed by the device. When issuing raw disk I/O, we'll address sectors using this size.

Physical sector size (4096 bytes)

This is the underlying physical storage unit. Writing smaller amounts may require the storage layer to perform read-modify-write operations. That means even though we can write to each logical sector seperately, at harware level writes and reads happen at physical sector size.
If we modify a single logical sector, internally, it may have to read all other logical sectors and rewrite everything back to physical sector.


To align with this specification, we are choosing 4096 as our block size for file system.


Structure/Layout of fileSystem:

1. Superblock

    Filesystem information and metadata locations. I guess this is metadata of metadata. Every Disk will be of different size so the metadata details and sizes will change so, whenever moon light fs encounters a disk which is formatted with moon light fs, it should be able to propely read and write.
    Size: 1 block(4096Bytes)
    Fields:
    Field	Size	Purpose
    Magic signature	|8 bytes	|Identifies MoonLightFS
    Version	|4 bytes	|Filesystem format version
    Block size	|4 bytes	|4096
    Total blocks	|8 bytes	|Total filesystem blocks
    Free blocks	|8 bytes	|Free-block counter
    Block bitmap start	|8 bytes	|Starting block of block bitmap
    Block bitmap length	|8 bytes	|Number of blocks
    Inode bitmap start	|8 bytes	|Starting block of Inode bitmap
    Inode bitmap length	|8 bytes	|Number of blocks
    Inode table start	|8 bytes	|Starting block
    Inode table length	|8 bytes	|Number of blocks
    Data region start	|8 bytes	|Starting block
    Data region length	|8 bytes	|Number of blocks
    Root inode number	|8 bytes	|Root directory inode
    Inode size	|4 bytes	|128 (How does file system knows, how to parse an inode? Guess a inode implementation per version stays same)
    Total inodes	|8 bytes	|1,048,576

    Total size 116 bytes out 4096 bytes.

2. Block allocation bitmap

    Tracks which filesystem blocks are occupied. Stright forward bitmap. We need blockCount number of bits, so the number linearly increases with the size of disk, but at the same inversly decreases with block size. But overall should be small in number. For my experimental disk of blockSize 512B and 64GiB size disk, we need 134217728 bits i.e (134217728/8/1024/1024)MiB, which is 16MiB for 64GiB disk, not too much.

    Turns out i misunderstood, the blocks here are file system blocks of size 4096 not disk logical bytes of 512. So for 64GiB disk, we will 64*2^30/2^12 => 2^6*2^18 => 2^24 blocks. So we will 2^24 bits as block allocation bitmap.
    We will only keep Data region bits as empty and mark all other regions will be marked as already full. 

    Total size: 2^4x2^20 bits => 16Mib => 2MiB => 512 blocks


3. Inode allocation bitmap

    Tracks which inodes are occupied.
    we plan to support a million files i.e 2^20 to be exact. 1,048,576 inodes are supported, so we need 2^20 bits
    Total size: 2^20 bits => 2^17 Bytes => 128KiB => 32 blocks

4. Inode table

    Metadata for every file and directory. This is possibly like fileName and all the block numbers each file occupies and directory and all it's files list kind of table

    This is a contiguous region containing fixed-size inode records.With 128-byte inodes and 1,048,576 entries:
    1,048,576 x 128 = 128MiB
    Each inode number has a predictable location: inode offset = inode table  + inode number x 128
    Here, the expression is a byte offset relative to the beginning of the disk.

    ByteOffset	|Size	|Field	|Description
    0	|1	|type	|Regular file or directory
    1	|1	|flags	|Additional inode flags
    2	|2	|mode	|Permission bits
    4	|4	|uid	|Owner user ID
    8	|4	|gid	|Owner group ID
    12	|4	|link_count	|Number of directory references
    16	|8	|size	|File size in bytes
    24	|8	|atime	|Last access time
    32	|8	|mtime	|Last modification time
    40	|8	|ctime	|Last metadata change time
    48	|8	|generation	|Inode generation number
    56	|48	|direct_blocks[6]	|Six direct block pointers
    104	|8	|single_indirect	|Pointer to a block of pointers
    112	|8	|double_indirect	|Pointer to a block of indirect pointers
    120	|8	|triple_indirect	|Pointer to a block of double-indirect pointers

    Total size: 128 Bytes
    Total size of inode table: 2^20x2^7 Bytes => 128 MiB => 32,768 blocks

    Folders are also stored as Inodes, with different type field.
    Its data block could contain:
    Name	Inode number
    hello.txt	1
    documents	2
    images	3

    It's data will be of this type. Each file inode and it's name length and finally length. Max file length 255 characters
    Field	Size
    Inode number	8 bytes
    Name length	2 bytes
    Name	Variable

5. Data region

    Actual file contents and directory entries. Sectors where actual file contents reside.

6. Backup superblock

    A copy of essential filesystem metadata, as metioned this is just a copy of the supoerblock
    Exactly same as Superblock(1), This will take 1 block. we will mark the last block as occupied after copying the data from superBlock. 



Implementation stages:

Stage	What we'll implement
1	Filesystem block abstraction (4096-byte blocks)
2	Superblock serialization and deserialization
3	Formatting a disk with the metadata layout
4	Block allocation bitmap
5	Inode allocation and inode table
6	Reading and writing file data
7	Directories and directory entries
8	Path resolution (/documents/notes.txt)
9	Deletion and free-space recovery
10	Crash consistency and journaling