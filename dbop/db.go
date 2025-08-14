package dbop

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"math/big"

	"main/gettxbyaddress"

	"reflect"

	"strings"
)

func QueryStartBlock() (string, error) {
	opts := options.Find().SetSort(bson.M{"_id": -1}).SetLimit(1)
	err, idres := GetDocuments(Dbcollectiontxdata, bson.M{}, &TxList{}, opts)
	//err, idres := GetDocuments(Dbcollectiontxdata, bson.M{"from": strings.ToLower(wallet.Hex())}, &TxList{}, opts)
	if err != nil {
		return "0", fmt.Errorf("query txdata error = %v", err)
	}
	if len(idres) == 0 {
		return "0", nil
	} else {
		res := idres[0].(*TxList)
		return res.BlockNumber, nil
	}
}

func InsertTxlist(results []gettxbyaddress.Result) error {
	for _, res := range results {
		hash := strings.ToLower(res.Hash)
		filter := bson.M{"txhash": hash}
		err, idres := GetDocuments(Dbcollectiontxdata, filter, &TxList{})
		if err != nil {
			return fmt.Errorf("InsertTransDB:err in getting Trans data: %v", err)
		}
		if len(idres) == 0 {
			//var res = TxList{
			//	Id:          utils.UUIDv4(),
			//	Blocknumber: logdata.BlockNumber,
			//	Timestamp:   timestamp,
			//	Address:     address,
			//	Func:        topic,
			//	From:        from,
			//	Operator:    to,
			//	Tokenid:     tokenIDInt,
			//	Txhash:      txhash,
			//	Logindex:    logdata.Index,
			//}
			err := InsertDocument(Dbcollectiontxdata, res)
			if err != nil {
				return fmt.Errorf("InsertTransDB:err in inserting tx data: %v", err)
			}
		}
	}
	return nil
}

var (
	decreaseliquidity string = "decreaseliquidity"
	collect           string = "collect"
)

func InsertTxLog(results []*types.Log) error {
	var pool string
	var types string = decreaseliquidity
	for _, res := range results {
		hash := strings.ToLower(res.TxHash.String())
		filter := bson.M{"txhash": hash, "logindex": res.Index}
		err, idres := GetDocuments(Dbcollectiontxdata, filter, &TxLogs{})
		if err != nil {
			return fmt.Errorf("InsertTransDB:err in getting Trans data: %v", err)
		}
		if len(idres) == 0 {
			amount0 := new(big.Int)
			amount1 := new(big.Int)

			//Burn
			if res.Topics[0].Hex() == "0x0c396cd989a39f4459b5fa1aed6a9a8dcdbc45908acfd67e028cd568da98982c" {
				pool = res.Address.Hex()
			}

			if res.Topics[0].Hex() == "0x70935338e69775456a85ddef226c395fb668b63fa0115f5f20610b388e6ca9c0" {
				pool = res.Address.Hex()
				types = collect
			}

			if res.Topics[0].Hex() == "0x26f6a048ee9138f2c0ce266f322cb99228e8d619ae2bff30c67f8dcf9d2377b4" || res.Topics[0].Hex() == "0x70935338e69775456a85ddef226c395fb668b63fa0115f5f20610b388e6ca9c0" {
				amount0.SetString(hexutil.Encode(res.Data)[2+64:2+64*2], 16)
				amount1.SetString(hexutil.Encode(res.Data)[2+64*2:], 16)
				insert := TxLogs{

					BlockNumber: res.BlockNumber,
					Pool:        pool,
					Topic:       res.Topics[0].Hex(),
					Amount0:     amount0.String(),
					Amount1:     amount1.String(),
					TxHash:      res.TxHash.Hex(),
					LogIndex:    res.Index,
					Type:        types,
				}
				err := InsertDocument(Dbcollectionfee, insert)
				if err != nil {
					return fmt.Errorf("InsertTransDB:err in inserting tx data: %v", err)
				}
			}
		}
	}
	return nil
}

func InsertDocument(dbcollection string, data interface{}) error {
	collection := GetCollection(dbcollection)
	_, err := collection.InsertOne(context.Background(), data)
	if err != nil {
		return fmt.Errorf("failed to insert document: %v", err)
	}
	return nil
}

func GetDocuments(collectionname string, filter bson.M, result interface{}, opts ...*options.FindOptions) (error, []interface{}) {
	collection := GetCollection(collectionname)
	cur, err := collection.Find(context.Background(), filter, opts...)
	if err != nil {
		return fmt.Errorf(fmt.Sprintf("failed to get documents: %v", err)), nil
	}
	defer cur.Close(context.Background())

	var results []interface{}
	for cur.Next(context.Background()) {
		// Create a new instance of the result type for each document
		res := reflect.New(reflect.TypeOf(result).Elem()).Interface()
		err := cur.Decode(res)
		if err != nil {
			return fmt.Errorf(fmt.Sprintf("failed to decode document: %v", err)), nil
		}
		results = append(results, res)
	}

	if err := cur.Err(); err != nil {
		return fmt.Errorf(fmt.Sprintf("cursor error: %v", err)), nil
	}

	return nil, results
}

func QueryBlock(txhash string) (string, string, error) {
	err, idres := GetDocuments(Dbcollectiontxdata, bson.M{"hash": txhash}, &TxList{})
	if err != nil {
		return "0", "", fmt.Errorf("query txdata error = %v", err)
	}
	if len(idres) != 0 {
		res := idres[0].(*TxList)
		return res.BlockNumber, res.From, nil
	}
	return "0", "", fmt.Errorf("query txdata error = %v", err)
}

func UpdateTxFee() error {
	err, idres := GetDocuments(Dbcollectionfee, bson.M{}, &TxLogs{})
	if err != nil {
		return fmt.Errorf("InsertTransDB:err in getting Trans data: %v", err)
	}
	if len(idres) != 0 {
		for _, res := range idres {
			data := res.(*TxLogs)
			bn, sender, err := QueryBlock(data.TxHash)
			if err != nil {
				return fmt.Errorf("query block info error = %v", err)
			}
			filter := bson.M{"txhash": data.TxHash}
			update := bson.M{"$set": bson.M{"blocknumber": bn, "from": sender}}
			err = UpdateDocument(Dbcollectionfee, filter, update)
			if err != nil {
				return fmt.Errorf("update fee error = %v", err)
			}

		}
	}
	return nil

}

func UpdateDocument(collectionname string, filter bson.M, update bson.M) error {
	//	fmt.Println("up")
	collection := GetCollection(collectionname)
	_, err := collection.UpdateMany(context.TODO(), filter, update)
	if err != nil {
		return fmt.Errorf("failed to update document: %v", err)
	}
	return nil
}
