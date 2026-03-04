(function ($){

    var app={
        init:function(){
            this.deleteConfirm();
            this.initCheckOut();
            this.changeCartNum();
            this.initCheckBox();
            this.isCheckedAll();

        },
        deleteConfirm:function(){
            $('.delete').click(function(){
                var flag=confirm('您确定要删除吗');
                return flag;
            })
        },    
        //监听去结算按钮的校验
        initCheckOut:function(){
            $(function(){
                $("#checkout").click(function(){
                    var allPrice=parseFloat($("#allPrice").html())//获取购物车中的商品总价
                    if (allPrice==0){
                        alert("购物车中没有选中任何商品")
                    }else{
                        location.href="/buy/checkout"//跳转到结算的界面
                    }
                })
            })
        },
        changeCartNum(){
            //减少购物车中的商品数量
            $('.decCart').click(function(){

                var goods_id=$(this).attr('goods_id')//获取购物车中的商品ID
                var goods_color=$(this).attr('goods_color')//获取购物车中的商品颜色
                var _that=this

                //ajax请求后端进行处理
                $.get('/cart/decCart?goods_id='+goods_id+'&goods_color='+goods_color,function(response){

                     if(response.success){
                        $('#allPrice').html(response.allPrice+'元')//更新商品的合计
                        $(_that).siblings('.input_center').find('input').val(response.num)//更新商品的数量
                        $(_that).parent().parent().siblings('.totalPrice').html(response.currentPrice+'元')//更新商品的合计
                        
                    }
                })

            });
            //增加购物车中的商品数量
            $('.incCart').click(function(){

                var goods_id=$(this).attr('goods_id')//获取购物车中的商品ID
                var goods_color=$(this).attr('goods_color')//获取购物车中的商品颜色
                var _that=this

                //ajax请求后端进行处理
                $.get('/cart/incCart?goods_id='+goods_id+'&goods_color='+goods_color,function(response){
                    if(response.success){
                        $('#allPrice').html(response.allPrice+'元')//更新商品的合计
                        $(_that).siblings('.input_center').find('input').val(response.num)//更新商品的数量
                        $(_that).parent().parent().siblings('.totalPrice').html(response.currentPrice+'元')//更新商品的合计
                       
                    }
                })
            });
        },

        initCheckBox(){
            //获取购物车全选的按钮是否被选中，如果被选中的话，则所有的checked都更改为选中状态，否则的话都改为取消的状态
            $('#checkAll').click(function(){
                
                if (this.checked){
                    //让cookie中商品的checked属性都等于true
                    $(':checkbox').prop('checked',true)
                    //flag=1表示全选
                    $.get('/cart/changeAllCart?flag=1',function(response){
                        if(response.success){
                            $('#allPrice').html(response.allPrice+'元')//改变商品的总价格
                        }
                    })
                    
                }else{
                    //让cookie中商品的checked属性都等于false
                    $(':checkbox').prop('checked',false)
                    //flag=0表示反选
                    $.get('/cart/changeAllCart?flag=0',function(response){
                        if(response.success){
                            $('#allPrice').html(response.allPrice+'元')//改变商品的总价格
                        }
                    })
                }
            });
            var _that=this;//保存外层的this指向
            //点击单个选择框的时候触发
            $('.cart_list :checkbox').click(function(){
                var goods_id=$(this).attr('goods_id')//获取购物车中的商品ID
                var goods_color=$(this).attr('goods_color')//获取购物车中的商品颜色
                $.get('/cart/changeOneCart?goods_id='+goods_id+'&goods_color='+goods_color,function(response){
                    if(response.success){
                        $('#allPrice').html(response.allPrice+'元')//改变商品的总价格
                    }
                })
                
                _that.isCheckedAll();//判断全选是否选择的函数
            });//注意这里的this指向,可以使用.bind(this):
               // bind表示跳到该函数的外层进行函数的调用，否则找不到该函数
        },
        //判断全选是否选择
        isCheckedAll(){
            var allNum=$('.cart_list :checkbox').size();//获取所有的选择框的数量
            var checkedNum=0;
            //循环遍历所有的cart_list下面的checkbox
            $('.cart_list :checkbox').each(function(){
                if ($(this).prop('checked')==true){
                    checkedNum++;//计算选中的checkbox的数量
                }
            });
            //判断获取的checkbox总数量是否和选中的checkbox数量相同，相同的话，则将全选的按钮更新为选中
            if (allNum==checkedNum){
                $('#checkAll').prop('checked',true)
            }else{
                $('#checkAll').prop('checked',false)
            }
        }

    }


    $(function(){
        app.init();
    })
})($)